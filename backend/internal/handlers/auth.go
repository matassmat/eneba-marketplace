package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/matassmat/eneba-marketplace/backend/internal/auth"
	"github.com/matassmat/eneba-marketplace/backend/internal/middleware"
)

// AuthHandler handles register, login and "who am I".
type AuthHandler struct {
	DB     *pgxpool.Pool
	Secret []byte // JWT signing key
}

// User is the public part of a user (never the password hash).
type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

// AuthResponse is returned by register and login.
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// The one message for every failed login, so it never reveals whether the
// email exists or only the password was wrong.
const invalidLogin = "Invalid email or password"

// Register handles POST /api/auth/register {email, password}.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	creds, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if !validEmail(creds.Email) {
		writeError(w, http.StatusBadRequest, "Please enter a valid email address")
		return
	}
	if problem := auth.PasswordProblem(creds.Password); problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}

	hash, err := auth.HashPassword(creds.Password)
	if err != nil {
		log.Printf("register hash: %v", err)
		writeError(w, http.StatusInternalServerError, "server error")
		return
	}

	var user User
	err = h.DB.QueryRow(r.Context(),
		`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email`,
		creds.Email, hash).Scan(&user.ID, &user.Email)

	// 23505 = unique_violation: users.email is UNIQUE, so this email exists already.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		writeError(w, http.StatusConflict, "Email is already registered")
		return
	}
	if err != nil {
		log.Printf("register insert: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	h.respondWithToken(w, http.StatusCreated, user)
}

// Login handles POST /api/auth/login {email, password}.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	creds, ok := readCredentials(w, r)
	if !ok {
		return
	}

	var user User
	var hash string
	err := h.DB.QueryRow(r.Context(),
		`SELECT id, email, password_hash FROM users WHERE email = $1`, creds.Email,
	).Scan(&user.ID, &user.Email, &hash)

	if errors.Is(err, pgx.ErrNoRows) {
		// Unknown email: still spend the time of one bcrypt check (see auth.SpendCheckTime).
		auth.SpendCheckTime(creds.Password)
		writeError(w, http.StatusUnauthorized, invalidLogin)
		return
	}
	if err != nil {
		log.Printf("login select: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if !auth.CheckPassword(hash, creds.Password) {
		writeError(w, http.StatusUnauthorized, invalidLogin)
		return
	}

	h.respondWithToken(w, http.StatusOK, user)
}

// Me handles GET /api/auth/me (behind RequireAuth): the user of the token.
// The frontend calls it on page load to check that a saved token still works.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())

	var user User
	err := h.DB.QueryRow(r.Context(), `SELECT id, email FROM users WHERE id = $1`, userID).
		Scan(&user.ID, &user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		// Valid token, but the user was deleted (e.g. the DB was re-seeded).
		writeError(w, http.StatusUnauthorized, "login required")
		return
	}
	if err != nil {
		log.Printf("me: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *AuthHandler) respondWithToken(w http.ResponseWriter, status int, user User) {
	token, err := auth.NewToken(h.Secret, user.ID, user.Email)
	if err != nil {
		log.Printf("sign token: %v", err)
		writeError(w, http.StatusInternalServerError, "server error")
		return
	}
	writeJSON(w, status, AuthResponse{Token: token, User: user})
}

// readCredentials parses the JSON body and normalizes the email
// (trimmed + lowercase, so "Alice@X.com " and "alice@x.com" are one account).
func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // ignore absurdly large bodies (1 MB max)
	var creds credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return creds, false
	}
	creds.Email = strings.ToLower(strings.TrimSpace(creds.Email))
	return creds, true
}

// validEmail uses the standard library's address parser. It also accepts
// "Name <a@b.c>", so we additionally require that the result is exactly the input.
func validEmail(email string) bool {
	if len(email) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email && strings.Contains(email[strings.LastIndex(email, "@"):], ".")
}
