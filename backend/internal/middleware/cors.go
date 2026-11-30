// Package middleware holds HTTP wrappers that run before every handler.
package middleware

import "net/http"

// CORS lets the browser call this API from the frontend's origin
// (e.g. http://localhost:5173), which is a different origin than :8080.
func CORS(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Vary", "Origin")

		// Before a non-simple request (e.g. POST with JSON) the browser sends an
		// OPTIONS "preflight" request. Answer it here and don't call the router.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
