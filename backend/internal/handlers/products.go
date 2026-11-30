// Package handlers contains the HTTP handlers (one function per endpoint).
package handlers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ProductHandler groups the product endpoints and holds what they need (the DB pool).
type ProductHandler struct {
	DB *pgxpool.Pool
}

// ProductSummary is one card in the product list.
type ProductSummary struct {
	ID                 int64    `json:"id"`
	Slug               string   `json:"slug"`
	Name               string   `json:"name"`
	Type               string   `json:"type"`
	Platform           string   `json:"platform"`
	Region             string   `json:"region"`
	Genres             []string `json:"genres"`
	ImageURL           string   `json:"image_url"`
	ReleaseDate        *string  `json:"release_date"`         // "YYYY-MM-DD" or null
	OriginalPriceCents int64    `json:"original_price_cents"` // "old" price shown crossed out
	FromPriceCents     *int64   `json:"from_price_cents"`     // cheapest offer, null if no offers
	OfferCount         int64    `json:"offer_count"`
	WishlistCount      int64    `json:"wishlist_count"`
}

// ProductDetail is the full product page: summary fields + extra text + offers.
type ProductDetail struct {
	ProductSummary
	Description string  `json:"description"`
	Publisher   string  `json:"publisher"`
	Offers      []Offer `json:"offers"`
}

// Offer is one seller's price for a product.
type Offer struct {
	ID             int64   `json:"id"`
	PriceCents     int64   `json:"price_cents"`
	Stock          int64   `json:"stock"` // number of keys with status 'available'
	SellerID       int64   `json:"seller_id"`
	SellerName     string  `json:"seller_name"`
	SellerRating   float64 `json:"seller_rating"`
	SellerVerified bool    `json:"seller_verified"`
}

// The SELECT part shared by the list and the detail query.
// LEFT JOIN LATERAL runs the small sub-query once per product row:
// it computes the "from price" (MIN offer price) and the number of offers.
const productSelect = `
SELECT p.id, p.slug, p.name, p.type, p.platform, p.region, p.genres, p.image_url,
       p.release_date::text, p.original_price_cents,
       o.from_price_cents, o.offer_count,
       (SELECT COUNT(*) FROM wishlists w WHERE w.product_id = p.id) AS wishlist_count
FROM products p
LEFT JOIN LATERAL (
    SELECT MIN(price_cents) AS from_price_cents, COUNT(*) AS offer_count
    FROM offers
    WHERE offers.product_id = p.id
) o ON true`

// Allowed ?sort= values. Using a fixed map (instead of putting user input
// into SQL) prevents SQL injection through the ORDER BY clause.
var sortOptions = map[string]string{
	"price_asc":  "o.from_price_cents ASC NULLS LAST, p.id",
	"price_desc": "o.from_price_cents DESC NULLS LAST, p.id",
	"newest":     "p.release_date DESC NULLS LAST, p.id",
}

// List handles GET /api/products
// Query params (all optional): search, platform, region, type, min_price, max_price
// (prices in cents, compared to the "from price"), sort = price_asc | price_desc | newest.
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	// We build the WHERE clause step by step. Every user value goes into
	// args and is referenced as $1, $2, ... so Postgres treats it as data, never as SQL.
	var where []string
	var args []any
	addArg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}

	search := strings.TrimSpace(q.Get("search"))
	if search != "" {
		n := addArg(search)
		// ILIKE   = simple "contains" match (case-insensitive).
		// <%      = pg_trgm word similarity: matches even with typos ("witchr" -> "Witcher").
		// Both can use the trigram GIN index on products.name.
		where = append(where, fmt.Sprintf("(p.name ILIKE '%%' || %s || '%%' OR %s <%% p.name)", n, n))
	}
	if v := q.Get("platform"); v != "" {
		where = append(where, "p.platform ILIKE "+addArg(v))
	}
	if v := q.Get("region"); v != "" {
		where = append(where, "p.region ILIKE "+addArg(v))
	}
	if v := q.Get("type"); v != "" {
		where = append(where, "p.type = "+addArg(v))
	}
	for param, op := range map[string]string{"min_price": ">=", "max_price": "<="} {
		v := q.Get(param)
		if v == "" {
			continue
		}
		cents, err := strconv.ParseInt(v, 10, 64)
		if err != nil || cents < 0 {
			writeError(w, http.StatusBadRequest, param+" must be a non-negative integer (cents)")
			return
		}
		where = append(where, "o.from_price_cents "+op+" "+addArg(cents))
	}

	sql := productSelect
	if len(where) > 0 {
		sql += "\nWHERE " + strings.Join(where, " AND ")
	}

	// Ordering: explicit ?sort= wins; otherwise best search match first; otherwise by name.
	sortParam := q.Get("sort")
	switch {
	case sortParam != "":
		orderBy, ok := sortOptions[sortParam]
		if !ok {
			writeError(w, http.StatusBadRequest, "sort must be one of: price_asc, price_desc, newest")
			return
		}
		sql += "\nORDER BY " + orderBy
	case search != "":
		sql += "\nORDER BY word_similarity($1, p.name) DESC, p.name"
	default:
		sql += "\nORDER BY p.name"
	}

	rows, err := h.DB.Query(r.Context(), sql, args...)
	if err != nil {
		log.Printf("list products: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	products := []ProductSummary{} // not nil, so an empty result is [] in JSON, not null
	for rows.Next() {
		var p ProductSummary
		if err := scanSummary(rows, &p); err != nil {
			log.Printf("scan product: %v", err)
			writeError(w, http.StatusInternalServerError, "database error")
			return
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		log.Printf("list products rows: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	writeJSON(w, http.StatusOK, products)
}

// Get handles GET /api/products/{slug}: the product plus all its offers.
func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug") // {slug} from the route pattern in main.go
	ctx := r.Context()

	// 1) The product itself (same columns as the list + description, publisher).
	var p ProductDetail
	err := h.DB.QueryRow(ctx, `
		SELECT p.id, p.slug, p.name, p.type, p.platform, p.region, p.genres, p.image_url,
		       p.release_date::text, p.original_price_cents,
		       (SELECT MIN(price_cents) FROM offers WHERE product_id = p.id) AS from_price_cents,
		       (SELECT COUNT(*) FROM offers WHERE product_id = p.id) AS offer_count,
		       (SELECT COUNT(*) FROM wishlists WHERE product_id = p.id) AS wishlist_count,
		       p.description, p.publisher
		FROM products p
		WHERE p.slug = $1`, slug,
	).Scan(
		&p.ID, &p.Slug, &p.Name, &p.Type, &p.Platform, &p.Region, &p.Genres, &p.ImageURL,
		&p.ReleaseDate, &p.OriginalPriceCents,
		&p.FromPriceCents, &p.OfferCount, &p.WishlistCount,
		&p.Description, &p.Publisher,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		log.Printf("get product: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	// 2) Its offers, cheapest first, with seller info and stock (available keys).
	rows, err := h.DB.Query(ctx, `
		SELECT o.id, o.price_cents,
		       (SELECT COUNT(*) FROM keys k WHERE k.offer_id = o.id AND k.status = 'available') AS stock,
		       s.id, s.name, s.rating::float8, s.verified
		FROM offers o
		JOIN sellers s ON s.id = o.seller_id
		WHERE o.product_id = $1
		ORDER BY o.price_cents, o.id`, p.ID)
	if err != nil {
		log.Printf("get offers: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	p.Offers = []Offer{}
	for rows.Next() {
		var o Offer
		if err := rows.Scan(&o.ID, &o.PriceCents, &o.Stock,
			&o.SellerID, &o.SellerName, &o.SellerRating, &o.SellerVerified); err != nil {
			log.Printf("scan offer: %v", err)
			writeError(w, http.StatusInternalServerError, "database error")
			return
		}
		p.Offers = append(p.Offers, o)
	}
	if err := rows.Err(); err != nil {
		log.Printf("get offers rows: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	writeJSON(w, http.StatusOK, p)
}

// scanSummary reads one row of productSelect into a ProductSummary.
// The order of fields must match the SELECT column order.
func scanSummary(rows pgx.Rows, p *ProductSummary) error {
	return rows.Scan(
		&p.ID, &p.Slug, &p.Name, &p.Type, &p.Platform, &p.Region, &p.Genres, &p.ImageURL,
		&p.ReleaseDate, &p.OriginalPriceCents,
		&p.FromPriceCents, &p.OfferCount, &p.WishlistCount,
	)
}
