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

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	home := &handlers.HomeHandler{DB: pool}
	products := &handlers.ProductHandler{DB: pool}

	// Go 1.22+ ServeMux understands "METHOD /path/{param}" patterns,
	// so no router library is needed.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/products", products.List)
	mux.HandleFunc("GET /api/products/{slug}", products.Get)

	filters := &handlers.FilterHandler{DB: pool}
	mux.HandleFunc("GET /api/filters", filters.Get)

	// Homepage blocks: one endpoint per block, grouped under /api/home/.
	mux.HandleFunc("GET /api/home/banners", home.Banners)
	mux.HandleFunc("GET /api/home/bestsellers", home.Bestsellers)
	mux.HandleFunc("GET /api/home/deals", home.Deals)

	// Every request goes through CORS first, then to the mux.
	handler := middleware.CORS(cfg.CORSOrigin, mux)

	addr := ":" + cfg.Port
	log.Printf("API listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
