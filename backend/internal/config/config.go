// Package config reads application settings from environment variables.
// For local development it can also load them from a .env file.
package config

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

// Config holds every setting the server needs.
type Config struct {
	DatabaseURL string // Postgres connection string (Neon)
	Port        string // HTTP port, e.g. "8080"
	CORSOrigin  string // frontend origin allowed to call the API
	JWTSecret   []byte // key that signs login tokens (JWT); checked in main.go (only the API needs it)

	// Payments (Stripe). Optional: when missing, the site still runs and only
	// checkout answers "Payments are not configured".
	StripeSecretKey     string // sk_test_... from the Stripe dashboard
	StripeWebhookSecret string // whsec_... (dashboard endpoint, or `stripe listen` locally)
	FrontendURL         string // where Stripe sends the buyer back, e.g. https://my-app.vercel.app (no default!)
}

// Load reads .env (if it exists) and then builds a Config from env variables.
func Load() (Config, error) {
	// A missing .env is fine (e.g. in production variables are set directly).
	if err := loadDotEnv(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}

	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        getEnv("PORT", "8080"),
		CORSOrigin:  getEnv("CORS_ORIGIN", "http://localhost:5173"), // Vite's default dev port
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),

		StripeSecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
		// No default on purpose: a wrong guess (e.g. localhost on Render) would
		// send paying customers to a page that doesn't exist.
		FrontendURL: strings.TrimRight(os.Getenv("FRONTEND_URL"), "/"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set (check backend/.env)")
	}

	return cfg, nil
}

// getEnv returns the variable's value, or fallback when it is empty.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv is a tiny .env parser: one KEY=VALUE per line,
// blank lines and lines starting with # are ignored.
// Variables that are already set in the real environment are NOT overwritten.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Split on the FIRST "=" only: the Neon URL itself contains "=" (?sslmode=require).
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`) // allow KEY="value"
		if _, alreadySet := os.LookupEnv(key); !alreadySet {
			os.Setenv(key, value)
		}
	}
	return scanner.Err()
}
