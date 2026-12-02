package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/matassmat/eneba-marketplace/backend/internal/auth"
)

// contextKey is a private type, so no other package can accidentally use the
// same context key and overwrite our value.
type contextKey struct{}

// UserID returns the logged-in user's id that RequireAuth / OptionalAuth put
// into the request context. ok is false for anonymous requests.
func UserID(ctx context.Context) (id int64, ok bool) {
	id, ok = ctx.Value(contextKey{}).(int64)
	return id, ok
}

// RequireAuth only lets requests through that carry a valid token in the
// header "Authorization: Bearer <token>". Everything else gets 401.
func RequireAuth(secret []byte, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := userFromHeader(secret, r)
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "login required"})
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, userID)))
	}
}

// OptionalAuth is for public endpoints that show a little more to logged-in
// users (e.g. "is this product in MY wishlist"). A missing or invalid token
// simply means "anonymous", never an error.
func OptionalAuth(secret []byte, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if userID, ok := userFromHeader(secret, r); ok {
			r = r.WithContext(context.WithValue(r.Context(), contextKey{}, userID))
		}
		next(w, r)
	}
}

// userFromHeader reads "Authorization: Bearer <token>" and verifies the token.
func userFromHeader(secret []byte, r *http.Request) (int64, bool) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found || token == "" {
		return 0, false
	}
	userID, err := auth.ParseToken(secret, token)
	if err != nil {
		return 0, false
	}
	return userID, true
}
