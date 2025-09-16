package main

import (
	"go-loadbalancer/pkg/balancer"
	"log"
	"net/http"
)

func main() {
	servers := []string{
		"http://localhost:9001",
		"http://localhost:9002",
		"http://localhost:9003",
	}

	lb := balancer.NewRoundRobinBalancer(servers)

	handler := func(w http.ResponseWriter, r *http.Request) {
		server := lb.Next()
		if server == nil {
			http.Error(w, "No servers available", http.StatusServiceUnavailable)
			return
		}
		server.Proxy.ServeHTTP(w, r)
	}

	http.HandleFunc("/", handler)
	log.Println("Load balancer running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

