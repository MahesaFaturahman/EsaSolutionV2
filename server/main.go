package main

import (
    "log"
    "net/http"

    "github.com/gorilla/mux"
)

func main() {
    r := mux.NewRouter()

    // Define your routes here
    r.HandleFunc("/api/contact", contactHandler).Methods("GET", "POST")
    r.HandleFunc("/api/portfolio", portfolioHandler).Methods("GET", "POST")
    r.HandleFunc("/api/service", serviceHandler).Methods("GET", "POST")

    // Middleware
    r.Use(loggingMiddleware)
    r.Use(corsMiddleware)

    // Start the server
    log.Println("Server is running on port 8080")
    if err := http.ListenAndServe(":8080", r); err != nil {
        log.Fatalf("Could not start server: %s\n", err)
    }
}

func contactHandler(w http.ResponseWriter, r *http.Request) {
    // Handler logic for contact
}

func portfolioHandler(w http.ResponseWriter, r *http.Request) {
    // Handler logic for portfolio
}

func serviceHandler(w http.ResponseWriter, r *http.Request) {
    // Handler logic for service
}

func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("Request: %s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        next.ServeHTTP(w, r)
    })
}