package main

import (
	"log"
	"net/http"

	"ecommerce/internal/database"
	"ecommerce/internal/handlers"
	"ecommerce/internal/middleware"
)

func main() {
	// Initialize database
	db, err := database.Init("ecommerce.db")
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create handler dependencies
	h := handlers.New(db)

	// Setup router
	mux := http.NewServeMux()

	// User routes
	mux.HandleFunc("/api/users", h.UsersHandler)
	mux.HandleFunc("/api/users/", h.UserHandler)
	mux.HandleFunc("/api/users/login", h.LoginHandler)

	// Product routes
	mux.HandleFunc("/api/products", h.ProductsHandler)
	mux.HandleFunc("/api/products/", h.ProductHandler)

	// Order routes
	mux.HandleFunc("/api/orders", h.OrdersHandler)
	mux.HandleFunc("/api/orders/", h.OrderHandler)

	// Health check
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Chain middleware: Recovery -> Logger -> Router
	handler := middleware.Recovery(middleware.Logger(mux))

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
