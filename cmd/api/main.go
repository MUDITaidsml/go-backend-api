package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Mudit/go_http_server/internal/database"
	"github.com/Mudit/go_http_server/internal/handlers"
)

func main() {
	// Initialize Database Connection
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatalf("Fatal error connecting to database: %v", err)
	}
	defer db.Close()

	// Initialize Handlers
	userHandler := &handlers.UserHandler{DB: db}

	// Initialize standard library ServeMux
	mux := http.NewServeMux()

	// Setup RESTful Routing
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userHandler.GetUsers(w, r)
		case http.MethodPost:
			userHandler.CreateUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy"}`))
	})

	// Define Server configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("🚀 Starting High-Performance Go Server on port %s...\n", port)
	
	// Start server (blocks until error)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
