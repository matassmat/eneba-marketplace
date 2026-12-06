// The API server entry point: load config, connect to the DB, register routes, listen.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/matassmat/eneba-marketplace/backend/internal/config"
	"github.com/matassmat/eneba-marketplace/backend/internal/db"
	"github.com/matassmat/eneba-marketplace/backend/internal/handlers"
	"github.com/matassmat/eneba-marketplace/backend/internal/middleware"
	"github.com/matassmat/eneba-marketplace/backend/internal/payments"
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

	// Payments are optional: without Stripe keys the site still works and
	// only checkout answers "Payments are not configured". Checkout needs BOTH
	// the secret key and FRONTEND_URL (where Stripe sends the buyer back).
	checkout := &handlers.CheckoutHandler{
		DB:            pool,
		WebhookSecret: cfg.StripeWebhookSecret,
		FrontendURL:   cfg.FrontendURL,
	}
	switch {
	case cfg.StripeSecretKey == "":
		log.Print("STRIPE_SECRET_KEY not set: checkout is disabled")
	case cfg.FrontendURL == "":
		log.Print("FRONTEND_URL not set: checkout is disabled (Stripe wouldn't know where to send buyers back)")
	default:
		checkout.Payments = payments.NewStripe(cfg.StripeSecretKey)
		log.Printf("checkout enabled: Stripe sends buyers back to %s", cfg.FrontendURL)
	}
	if cfg.StripeWebhookSecret == "" {
		log.Print("STRIPE_WEBHOOK_SECRET not set: payments can't be confirmed")
	}

	// Safety net: every 5 minutes, give back keys of payments that were
	// abandoned and whose "expired" webhook never arrived. (Checkout also runs
	// this check itself, so a slower interval is fine and lets the database
	// rest more.)
	go func() {
		for range time.Tick(5 * time.Minute) {
			if n, err := handlers.ReleaseExpiredReservations(context.Background(), pool); err != nil {
				log.Printf("release expired reservations: %v", err)
			} else if n > 0 {
				log.Printf("released %d expired reservation(s)", n)
			}
		}
	}()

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
	mux.HandleFunc("GET /api/orders/by-session/{sessionId}", requireAuth(orders.BySession))

	// Checkout. The webhook has no login: Stripe calls it, and it's protected
	// by the Stripe-Signature check instead.
	mux.HandleFunc("POST /api/checkout", requireAuth(checkout.Create))
	mux.HandleFunc("POST /api/checkout/cancel", requireAuth(checkout.Cancel))
	mux.HandleFunc("POST /api/stripe/webhook", checkout.Webhook)

	// Every request goes through CORS first, then to the mux.
	handler := middleware.CORS(cfg.CORSOrigin, middleware.RejectNullBytes(mux))

	// Timeouts protect the server from clients that connect and then send or
	// read very slowly (each open connection costs memory).
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Graceful shutdown: on Ctrl+C or when Render stops the old version
	// during a deploy (SIGTERM), stop accepting new requests but let the
	// running ones (e.g. a checkout) finish, for at most 10 seconds.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Printf("API listening on http://localhost%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done() // wait for the stop signal
	log.Print("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
