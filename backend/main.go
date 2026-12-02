// The API server entry point: load config, connect to the DB, register routes, listen.
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/matassmat/eneba-marketplace/backend/internal/config"
	"github.com/matassmat/eneba-marketplace/backend/internal/db"
	"github.com/matassmat/eneba-marketplace/backend/internal/handlers"
	"github.com/matassmat/eneba-marketplace/backend/internal/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// No default on purpose: a guessable secret would let anyone create valid tokens.
	if len(cfg.JWTSecret) < 32 {
		log.Fatal("config: JWT_SECRET must be set and at least 32 characters (generate one: openssl rand -hex 32)")
	}

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	home := &handlers.HomeHandler{DB: pool}
	products := &handlers.ProductHandler{DB: pool}
	authH := &handlers.AuthHandler{DB: pool, Secret: cfg.JWTSecret}
	wishlist := &handlers.WishlistHandler{DB: pool}
	orders := &handlers.OrderHandler{DB: pool}

	// Wrappers that check the "Authorization: Bearer <token>" header first.
	requireAuth := func(h http.HandlerFunc) http.HandlerFunc { return middleware.RequireAuth(cfg.JWTSecret, h) }
	optionalAuth := func(h http.HandlerFunc) http.HandlerFunc { return middleware.OptionalAuth(cfg.JWTSecret, h) }

	// Go 1.22+ ServeMux understands "METHOD /path/{param}" patterns,
	// so no router library is needed.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/products", products.List)
	mux.HandleFunc("GET /api/products/{slug}", optionalAuth(products.Get)) // + in_wishlist when logged in

	filters := &handlers.FilterHandler{DB: pool}
	mux.HandleFunc("GET /api/filters", filters.Get)

	// Homepage blocks: one endpoint per block, grouped under /api/home/.
	mux.HandleFunc("GET /api/home/banners", home.Banners)
	mux.HandleFunc("GET /api/home/bestsellers", home.Bestsellers)
	mux.HandleFunc("GET /api/home/deals", home.Deals)

	// Accounts. Register/login are public; the rest needs a valid token.
	mux.HandleFunc("POST /api/auth/register", authH.Register)
	mux.HandleFunc("POST /api/auth/login", authH.Login)
	mux.HandleFunc("GET /api/auth/me", requireAuth(authH.Me))

	mux.HandleFunc("GET /api/wishlist", requireAuth(wishlist.List))
	mux.HandleFunc("PUT /api/wishlist/{productId}", requireAuth(wishlist.Add))
	mux.HandleFunc("DELETE /api/wishlist/{productId}", requireAuth(wishlist.Remove))

	mux.HandleFunc("GET /api/orders", requireAuth(orders.List))

	// Every request goes through CORS first, then to the mux.
	handler := middleware.CORS(cfg.CORSOrigin, mux)

	addr := ":" + cfg.Port
	log.Printf("API listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
