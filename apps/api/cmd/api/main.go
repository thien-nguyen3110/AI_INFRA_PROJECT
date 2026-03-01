package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

type HealthResponse struct {
	OK bool `json:"ok"`
}

func main() {
	// Load environment variables
	_ = godotenv.Load("../../.env")

	// Get configuration
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	// Create router
	r := chi.NewRouter()

	// Health check endpoint
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(HealthResponse{OK: true})
	})

	// Future endpoints will go here
	// r.Post("/v1/agents", ...)
	// r.Get("/v1/agents/{id}", ...)
	// r.Post("/v1/runs", ...)

	// Start server
	addr := fmt.Sprintf(":%s", port)
	log.Printf("🚀 AgentOps Lite API starting on http://localhost:%s", port)
	log.Printf("📊 Health check: GET http://localhost:%s/healthz", port)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
	else{
		return;
	}
}

