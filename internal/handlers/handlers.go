package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

// Handler holds shared dependencies for all HTTP handlers.
type Handler struct {
	db *sql.DB
}

// New creates a new Handler with the given database.
func New(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// jsonResponse writes a JSON response with the given status code.
func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// jsonError writes a JSON error response.
func jsonError(w http.ResponseWriter, message string, status int) {
	jsonResponse(w, map[string]string{"error": message}, status)
}

// methodNotAllowed returns a 405 Method Not Allowed response.
func methodNotAllowed(w http.ResponseWriter) {
	jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
}
