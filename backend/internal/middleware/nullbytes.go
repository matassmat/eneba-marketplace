package middleware

import (
	"net/http"
	"strings"
)

// RejectNullBytes answers 400 when the URL contains a NUL byte (%00).
// Postgres can't store NUL in text, so such a value would otherwise reach the
// database and fail there with a 500 "database error".
func RejectNullBytes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.ContainsRune(r.URL.Path, 0) || strings.Contains(r.URL.RawQuery, "%00") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid characters in the URL"}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
