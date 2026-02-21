package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", healthHandler)

	// User service
	store := NewUserStore()
	registerUserHandlers(mux, store)

	fmt.Println("Server starting on :8080")
	fmt.Println("Endpoints: GET /health, GET/POST /users, GET/DELETE /users/{id}")
	http.ListenAndServe(":8080", mux)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status": "ok"}`)
}
