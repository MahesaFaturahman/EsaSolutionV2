package middleware

import (
    "net/http"
    "strings"
)

// AuthMiddleware is a middleware function that checks for a valid token in the request headers.
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" || !isValidToken(token) {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        next.ServeHTTP(w, r)
    })
}

// isValidToken checks if the provided token is valid.
func isValidToken(token string) bool {
    // Here you can implement your token validation logic
    // For example, you might want to check if the token starts with "Bearer "
    return strings.HasPrefix(token, "Bearer ")
}