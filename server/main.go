package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type Response struct {
	Message   string    `json:"message"`
	ServerID  string    `json:"server_id"`
	Timestamp time.Time `json:"timestamp"`
	Port      string    `json:"port"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func helloHandler(serverID, port string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		response := Response{
			Message:   fmt.Sprintf("Hello from server %s!", serverID),
			ServerID:  serverID,
			Timestamp: time.Now(),
			Port:      port,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)

		log.Printf("Request handled by server %s on port %s", serverID, port)
	}
}

func main() {
	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	// Get server ID from environment variable or use default
	serverID := os.Getenv("SERVER_ID")
	if serverID == "" {
		serverID = port
	}

	http.HandleFunc("/", helloHandler(serverID, port))
	http.HandleFunc("/health", healthHandler)

	addr := ":" + port
	log.Printf("Server %s starting on port %s", serverID, port)
	log.Printf("Endpoints:")
	log.Printf("  GET /       - Main endpoint")
	log.Printf("  GET /health - Health check")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
