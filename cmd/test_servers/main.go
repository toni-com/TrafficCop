package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// make channel to listen for Ctrl+C
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	// Launch 3 servers in background goroutines
	go startServer("8081")
	go startServer("8082")
	go startServer("8083")

	// Block here until Ctrl+C
	<-stop
	fmt.Println("\nStopping test servers...")
}

func startServer(port string) {
	mux := http.NewServeMux()

	// use Closure for port number in handler
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("Server %s received request\n", port)
		_, err := fmt.Fprintf(w, "Hello from Server %s\n", port)
		if err != nil {
			return
		}
	})

	fmt.Printf("Starting backend server on port %s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
