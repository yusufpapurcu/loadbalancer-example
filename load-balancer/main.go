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
	"time"
)

type Server struct {
	URL     *url.URL
	Healthy bool
	mu      sync.RWMutex
}

func (s *Server) SetHealthy(healthy bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Healthy = healthy
}

func (s *Server) IsHealthy() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Healthy
}

type LoadBalancer struct {
	servers []*Server
	current int
	mu      sync.Mutex
}

func NewLoadBalancer(serverURLs []string) (*LoadBalancer, error) {
	servers := make([]*Server, len(serverURLs))
	for i, serverURL := range serverURLs {
		u, err := url.Parse(serverURL)
		if err != nil {
			return nil, fmt.Errorf("failed to parse URL %s: %w", serverURL, err)
		}
		servers[i] = &Server{
			URL:     u,
			Healthy: true, // Assume healthy initially
		}
	}
	return &LoadBalancer{
		servers: servers,
		current: 0,
	}, nil
}

func (lb *LoadBalancer) getNextServer() *url.URL {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// Try to find a healthy server
	totalServers := len(lb.servers)
	for i := 0; i < totalServers; i++ {
		server := lb.servers[lb.current]
		if server.IsHealthy() {
			lb.current = (lb.current + 1) % totalServers
			return server.URL
		}
	}

	// No healthy servers found
	return nil
}

func (lb *LoadBalancer) checkHealth(server *Server) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	healthURL := server.URL.String() + "/health"
	resp, err := client.Get(healthURL)

	if err != nil {
		log.Printf("Health check failed for %s: %v", server.URL.String(), err)
		server.SetHealthy(false)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		if !server.IsHealthy() {
			log.Printf("Server %s is now healthy", server.URL.String())
		}
		server.SetHealthy(true)
	} else {
		log.Printf("Server %s returned unhealthy status: %d", server.URL.String(), resp.StatusCode)
		server.SetHealthy(false)
	}
}

func (lb *LoadBalancer) startHealthChecks(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			for _, server := range lb.servers {
				go lb.checkHealth(server)
			}
		}
	}()
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	targetServer := lb.getNextServer()
	if targetServer == nil {
		http.Error(w, "No healthy servers available", http.StatusServiceUnavailable)
		return
	}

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

	// Start health checks every 5 seconds
	lb.startHealthChecks(5 * time.Second)
	log.Println("Health checks started (interval: 10s)")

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
