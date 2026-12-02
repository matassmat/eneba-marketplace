package handlers

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// HomeHandler serves the homepage blocks. Each block has its own endpoint, so
// the frontend loads them independently and one failing block can't break the page.
type HomeHandler struct {
	DB *pgxpool.Pool
}

// Banner is one promo banner on the homepage.
type Banner struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	ImageURL string `json:"image_url"`
	LinkURL  string `json:"link_url"`
	Position int    `json:"position"`
}

// How many products the bestsellers and deals rows show.
const homeRowLimit = 10

// setCache lets the browser reuse a successful response for 60 seconds instead
// of asking again. Homepage data changes rarely, and it saves requests to a
// sleeping (slow to wake up) server. Only called on success, so errors aren't cached.
func setCache(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "public, max-age=60")
}

// Banners handles GET /api/home/banners: active banners, ordered by position.
func (h *HomeHandler) Banners(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT id, title, subtitle, image_url, link_url, position
		FROM banners
		WHERE active
		ORDER BY position, id`)
	if err != nil {
		log.Printf("banners: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	banners := []Banner{} // not nil, so "no banners" is [] in JSON, not null
	for rows.Next() {
		var b Banner
		if err := rows.Scan(&b.ID, &b.Title, &b.Subtitle, &b.ImageURL, &b.LinkURL, &b.Position); err != nil {
			log.Printf("scan banner: %v", err)
			writeError(w, http.StatusInternalServerError, "database error")
			return
		}
		banners = append(banners, b)
	}
	if err := rows.Err(); err != nil {
		log.Printf("banners rows: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	setCache(w)
	writeJSON(w, http.StatusOK, banners)
}

// Bestsellers handles GET /api/home/bestsellers:
// the 10 products with the most sold keys (only products sold at least once).
func (h *HomeHandler) Bestsellers(w http.ResponseWriter, r *http.Request) {
	h.productRow(w, r, "bestsellers",
		"WHERE "+soldCount+" > 0 ORDER BY "+sortOptions["bestselling"])
}

// Deals handles GET /api/home/deals:
// the 10 in-stock products with the biggest discount (from price vs. original price).
func (h *HomeHandler) Deals(w http.ResponseWriter, r *http.Request) {
	// from_price_cents IS NOT NULL = something is in stock;
	// < original = there is a real discount.
	h.productRow(w, r, "deals",
		"WHERE o.from_price_cents IS NOT NULL AND o.from_price_cents < p.original_price_cents"+
			" ORDER BY "+sortOptions["discount"])
}

// productRow runs the SAME product query as the store list (productColumns +
// productFrom from products.go, so "from price" and stock rules are identical),
// with its own WHERE/ORDER BY, and returns the usual ProductSummary JSON.
// whereOrder only ever contains SQL written in this file, never user input.
func (h *HomeHandler) productRow(w http.ResponseWriter, r *http.Request, name, whereOrder string) {
	products, err := queryProducts(r.Context(), h.DB,
		productColumns+productFrom+"\n"+whereOrder+"\nLIMIT $1", homeRowLimit)
	if err != nil {
		log.Printf("%s: %v", name, err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	setCache(w)
	writeJSON(w, http.StatusOK, products)
}

// queryProducts runs a product query and scans every row with scanSummary.
func queryProducts(ctx context.Context, db *pgxpool.Pool, sql string, args ...any) ([]ProductSummary, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []ProductSummary{}
	for rows.Next() {
		var p ProductSummary
		if err := scanSummary(rows, &p); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}
