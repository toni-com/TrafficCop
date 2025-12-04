package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"text/tabwriter"
	"time"
)

func main() {
	// CONFIGURATION
	totalRequests := 75000
	concurrency := 10 // Limit active connections
	url := "http://localhost:3030"

	fmt.Printf("Starting Benchmark: Sending %d requests (%d concurrent) to %s...\n\n", totalRequests, concurrency, url)

	results := make(map[string]int)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// This prevents running out of file descriptors
	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
		},
	}

	// job channel
	jobs := make(chan int, totalRequests)

	// start workers
	start := time.Now()
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				doRequest(client, url, &mu, results)
			}
		}()
	}

	// Send Jobs
	for i := 0; i < totalRequests; i++ {
		jobs <- i
	}
	close(jobs)

	// Wait for workers
	wg.Wait()
	duration := time.Since(start)

	printSummary(results, totalRequests, duration)
}

func doRequest(client *http.Client, url string, mu *sync.Mutex, results map[string]int) {
	resp, err := client.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	// check for 503s explicitly
	if resp.StatusCode != http.StatusOK {
		mu.Lock()
		results[fmt.Sprintf("Error %d", resp.StatusCode)]++
		mu.Unlock()
		return
	}

	body, _ := io.ReadAll(resp.Body)
	content := strings.TrimSpace(string(body))

	parts := strings.Split(content, " ")
	if len(parts) > 0 {
		serverName := parts[len(parts)-1]
		mu.Lock()
		results[serverName]++
		mu.Unlock()
	}
}

func printSummary(results map[string]int, total int, duration time.Duration) {
	fmt.Printf("\n\n Completed in %v\n\n", duration)
	fmt.Println("Load Distribution Summary:")
	fmt.Println("---------------------------------------------------------")

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "SERVER\t| HITS\t| PERCENTAGE\t| EXPECTED WEIGHT")
	fmt.Fprintln(w, "------\t| ----\t| ----------\t| ---------------")

	var keys []string
	for k := range results {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	successCount := 0
	for _, k := range keys {
		hits := results[k]
		successCount += hits
		percent := (float64(hits) / float64(total)) * 100

		expected := "Normal (1)"
		if k == "8082" {
			expected = "HEAVY  (3)"
		}

		fmt.Fprintf(w, "%s\t| %d\t| %.1f%%\t| %s\n", k, hits, percent, expected)
	}
	w.Flush()
	fmt.Println("---------------------------------------------------------")
	fmt.Printf("Total Success: %d / %d\n", successCount, total)
}
