package middleware

import (
    "log"
    "net/http"
    "time"
)

// LoggingMiddleware logs the details of each incoming request
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        // Process the request
        next.ServeHTTP(w, r)

        // Log the request details
        log.Printf("Method: %s, URL: %s, Duration: %s", r.Method, r.URL.Path, time.Since(start))
    })
}