package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
)

type LoadBalancer struct {
	servers []*url.URL
	current int
	mu      sync.Mutex
}

func NewLoadBalancer(serverURLs []string) (*LoadBalancer, error) {
	servers := make([]*url.URL, len(serverURLs))
	for i, serverURL := range serverURLs {
		u, err := url.Parse(serverURL)
		if err != nil {
			return nil, fmt.Errorf("failed to parse URL %s: %w", serverURL, err)
		}
		servers[i] = u
	}
	return &LoadBalancer{
		servers: servers,
		current: 0,
	}, nil
}

func (lb *LoadBalancer) getNextServer() *url.URL {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	server := lb.servers[lb.current]
	lb.current = (lb.current + 1) % len(lb.servers)
	return server
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	targetServer := lb.getNextServer()

	log.Printf("Forwarding request to: %s", targetServer.String())

	proxy := httputil.NewSingleHostReverseProxy(targetServer)
	proxy.ServeHTTP(w, r)
}

func main() {
	// Get backend servers from environment variable or use defaults
	backendServersEnv := os.Getenv("BACKEND_SERVERS")
	var backendServers []string

	if backendServersEnv != "" {
		backendServers = strings.Split(backendServersEnv, ",")
	} else {
		// Default servers for local testing
		backendServers = []string{
			"http://localhost:8081",
			"http://localhost:8082",
			"http://localhost:8083",
		}
	}

	lb, err := NewLoadBalancer(backendServers)
	if err != nil {
		log.Fatalf("Failed to create load balancer: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Load balancer started on port %s", port)
	log.Printf("Forwarding to servers: %v", backendServers)

	if err := http.ListenAndServe(addr, lb); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
