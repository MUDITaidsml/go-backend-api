package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Mudit/go_http_server/internal/models"
)

type UserHandler struct {
	DB *sql.DB
}

// simulateBackgroundWork demonstrates handling concurrent requests with goroutines
func simulateBackgroundWork(email string) {
	log.Printf("[Goroutine] Starting background processing for user: %s\n", email)
	time.Sleep(2 * time.Second)
	log.Printf("[Goroutine] Successfully sent welcome email to: %s\n", email)
}

// respondJSON is a utility for sending JSON responses
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(response)
}

// respondError is a utility for sending error responses
func respondError(w http.ResponseWriter, code int, message string) {
	respondJSON(w, code, map[string]string{"error": message})
}

// CreateUser handles POST requests to create a new user
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var u models.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	// PRO FEATURE: Context Timeout (prevents hanging queries if DB is slow)
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO users (first_name, last_name, email) 
		VALUES ($1, $2, $3) 
		RETURNING id, created_at`
	
	err := h.DB.QueryRowContext(ctx, query, u.FirstName, u.LastName, u.Email).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create user. Email may already exist.")
		return
	}

	// Trigger concurrent background processing (goroutine)
	go simulateBackgroundWork(u.Email)

	respondJSON(w, http.StatusCreated, u)
}

// GetUsers handles GET requests to retrieve all users
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	// PRO FEATURE: Context Timeout
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := h.DB.QueryContext(ctx, "SELECT id, first_name, last_name, email, created_at FROM users")
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch users")
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.CreatedAt); err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}
		users = append(users, u)
	}

	respondJSON(w, http.StatusOK, users)
}
