package main

import (
	"TrafficCop/internal/backend"
	"TrafficCop/internal/serverpool"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"
)

var ServerPool = serverpool.ServerPool{} // not good practice but ill skip for now

func main() {
	u1, _ := url.Parse("http://localhost:8081")
	u2, _ := url.Parse("http://localhost:8082")
	u3, _ := url.Parse("http://localhost:8083")

	ServerPool.Servers = []*backend.Backend{
		backend.NewBackend(u1),
		backend.NewBackend(u2),
		backend.NewBackend(u3),
	}

	go healthCheck()

	http.HandleFunc("/", loadBalancer)

	fmt.Println("Load Balancer started at :3030")
	if err := http.ListenAndServe(":3030", nil); err != nil {
		log.Fatal(err)
	}
}

func loadBalancer(w http.ResponseWriter, r *http.Request) {
	be := ServerPool.GetNextPeer()
	if be == nil {
		http.Error(w, "Service not available", http.StatusServiceUnavailable)
		return
	}
	be.Serve(w, r)
}

func healthCheck() {
	t := time.NewTicker(20 * time.Second)
	for {
		select {
		case <-t.C:
			log.Println("Starting health check...")
			ServerPool.HealthCheck()
			log.Println("Health check completed")
		}
	}
}
