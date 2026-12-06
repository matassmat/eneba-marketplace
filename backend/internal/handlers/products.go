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
	"github.com/matassmat/eneba-marketplace/backend/internal/middleware"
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
	FromPriceCents     *int64   `json:"from_price_cents"`     // cheapest offer WITH stock, null if none
	OfferCount         int64    `json:"offer_count"`          // offers that have stock
	WishlistCount      int64    `json:"wishlist_count"`
}

// ProductDetail is the full product page: summary fields + extra text + offers.
type ProductDetail struct {
	ProductSummary
	Description string  `json:"description"`
	Publisher   string  `json:"publisher"`
	InWishlist  bool    `json:"in_wishlist"` // in the logged-in user's wishlist (false if not logged in)
	Offers      []Offer `json:"offers"`
}

// ProductPage is the response of GET /api/products: one page of products
// plus the total number of matches, so the frontend can show page numbers.
type ProductPage struct {
	Items    []ProductSummary `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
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

// Only offers that still have at least one available key count as "in stock".
// Used for the from price and offer_count in both the list and the detail query.
const inStock = `EXISTS (SELECT 1 FROM keys k WHERE k.offer_id = offers.id AND k.status = 'available')`

// The FROM part of the list query. LEFT JOIN LATERAL runs the small sub-query
// once per product row: it computes the "from price" (MIN price of in-stock
// offers) and the number of in-stock offers.
const productFrom = `
FROM products p
LEFT JOIN LATERAL (
    SELECT MIN(price_cents) AS from_price_cents, COUNT(*) AS offer_count
    FROM offers
    WHERE offers.product_id = p.id AND ` + inStock + `
) o ON true`

const productColumns = `
SELECT p.id, p.slug, p.name, p.type, p.platform, p.region, p.genres, p.image_url,
       p.release_date::text, p.original_price_cents,
       o.from_price_cents, o.offer_count,
       (SELECT COUNT(*) FROM wishlists w WHERE w.product_id = p.id) AS wishlist_count`

// How many keys of this product were sold (over all its offers).
// Used by ?sort=bestselling and by the homepage bestsellers block.
const soldCount = `(SELECT COUNT(*) FROM keys k JOIN offers so ON so.id = k.offer_id
    WHERE so.product_id = p.id AND k.status = 'sold')`

// Discount of the "from price" vs. the original price, 0..1 (0.45 = 45% off).
// ::float8 avoids integer division (59/100 would be 0); NULLIF avoids dividing by 0.
// It is NULL when nothing is in stock. Used by ?sort=discount and the deals block.
const discount = `((p.original_price_cents - o.from_price_cents)::float8 / NULLIF(p.original_price_cents, 0))`

// Limits for query parameters (a cap stops e.g. ?page_size=1000000).
const (
	defaultPageSize = 20
	maxPageSize     = 100
	maxPage         = 10000
	maxPriceCents   = 100_000_000 // 1 million euros, far above any product
	maxSearchLength = 100
)

// searchThreshold: how similar (0..1) a search must be to count as a typo
// match. Measured on the catalog: 0.45 finds "hogwrts" (0.55) and "sekro"
// (0.50) but not noise like "fifa" -> "GTA Five" (0.40). pg_trgm's default
// for the <% operator is 0.6, which missed those typos.
// Note: an explicit function call (instead of the <% operator) can't use the
// trigram index; with a small catalog the full scan costs nothing. For a big
// catalog: SET LOCAL pg_trgm.word_similarity_threshold = 0.45 and use <%.
const searchThreshold = "0.45"

// escapeLike makes \, % and _ normal characters inside a LIKE/ILIKE pattern
// (used together with ESCAPE '\' in the SQL).
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// Allowed ?sort= values. Using a fixed map (instead of putting user input
// into SQL) prevents SQL injection through the ORDER BY clause.
var sortOptions = map[string]string{
	// Every option ends with p.id so rows with equal values always come in the
	// same order; otherwise a product could appear on two pages or on none.
	"price_asc":   "o.from_price_cents ASC NULLS LAST, p.id",
	"price_desc":  "o.from_price_cents DESC NULLS LAST, p.id",
	"newest":      "p.release_date DESC NULLS LAST, p.id",
	"bestselling": soldCount + " DESC, p.id",
	"discount":    discount + " DESC NULLS LAST, p.id",
}

// List handles GET /api/products
// Query params (all optional): search, platform, region, type, min_price, max_price
// (prices in cents, compared to the "from price"),
// sort = price_asc | price_desc | newest | bestselling | discount,
// page (default 1), page_size (default 20, max 100).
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
	if len(search) > maxSearchLength {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("search must be at most %d characters", maxSearchLength))
		return
	}
	if search != "" {
		n := addArg(search) // stays $1: the ORDER BY below uses it for relevance
		// In ILIKE, % and _ are wildcards ("%" alone would match everything).
		// escapeLike turns them into normal characters for the "contains" match.
		like := addArg(escapeLike(search))
		// Search looks at p.search_text = name + aliases ("GTA 5") + platform + region
		// (a generated column, see migrations/004_search_aliases.sql).
		// ILIKE           = simple "contains" match (case-insensitive).
		// word_similarity = pg_trgm typo match ("witchr" -> "Witcher", "hogwrts" -> "Hogwarts").
		where = append(where, fmt.Sprintf(
			`(p.search_text ILIKE '%%' || %s || '%%' ESCAPE '\' OR word_similarity(%s, p.search_text) >= %s)`,
			like, n, searchThreshold))
	}
	// Exact match, ignoring upper/lower case (not ILIKE, so "%" can't match everything).
	if v := q.Get("platform"); v != "" {
		where = append(where, "lower(p.platform) = lower("+addArg(v)+")")
	}
	if v := q.Get("region"); v != "" {
		where = append(where, "lower(p.region) = lower("+addArg(v)+")")
	}
	if v := q.Get("type"); v != "" {
		where = append(where, "p.type = "+addArg(v))
	}
	for param, op := range map[string]string{"min_price": ">=", "max_price": "<="} {
		v := q.Get(param)
		if v == "" {
			continue
		}
		// The price column is a 32-bit integer, so bigger numbers would make
		// Postgres fail (500). Reject them here with a clear 400 instead.
		cents, err := strconv.ParseInt(v, 10, 64)
		if err != nil || cents < 0 || cents > maxPriceCents {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("%s must be a whole number of cents from 0 to %d", param, maxPriceCents))
			return
		}
		where = append(where, "o.from_price_cents "+op+" "+addArg(cents))
	}

	// A cap on page stops (page-1)*page_size from overflowing into a negative OFFSET.
	page, err := intParam(q.Get("page"), 1)
	if err != nil || page < 1 || page > maxPage {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("page must be an integer from 1 to %d", maxPage))
		return
	}
	pageSize, err := intParam(q.Get("page_size"), defaultPageSize)
	if err != nil || pageSize < 1 || pageSize > maxPageSize {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("page_size must be an integer between 1 and %d", maxPageSize))
		return
	}

	// FROM + WHERE is shared by the count query and the page query,
	// so the total always matches the filters.
	fromWhere := productFrom
	if len(where) > 0 {
		fromWhere += "\nWHERE " + strings.Join(where, " AND ")
	}

	// 1) Total number of matching products (ignores page/page_size).
	var total int64
	if err := h.DB.QueryRow(r.Context(), "SELECT COUNT(*)"+fromWhere, args...).Scan(&total); err != nil {
		log.Printf("count products: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	// 2) The requested page.
	sql := productColumns + fromWhere

	// Ordering: explicit ?sort= wins; otherwise best search match first; otherwise by name.
	sortParam := q.Get("sort")
	switch {
	case sortParam != "":
		orderBy, ok := sortOptions[sortParam]
		if !ok {
			writeError(w, http.StatusBadRequest, "sort must be one of: price_asc, price_desc, newest, bestselling, discount")
			return
		}
		sql += "\nORDER BY " + orderBy
	case search != "":
		sql += "\nORDER BY word_similarity($1, p.search_text) DESC, p.name, p.id"
	default:
		sql += "\nORDER BY p.name, p.id"
	}
	// LIMIT = how many rows, OFFSET = how many to skip. Page 3 of 20 skips 40.
	sql += "\nLIMIT " + addArg(pageSize) + " OFFSET " + addArg((page-1)*pageSize)

	products, err := queryProducts(r.Context(), h.DB, sql, args...) // shared helper (home.go)
	if err != nil {
		log.Printf("list products: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	writeJSON(w, http.StatusOK, ProductPage{Items: products, Total: total, Page: page, PageSize: pageSize})
}

// Get handles GET /api/products/{slug}: the product plus all its offers.
func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug") // {slug} from the route pattern in main.go
	ctx := r.Context()
	// Set by OptionalAuth when a valid token was sent; 0 = anonymous (no user has id 0).
	userID, _ := middleware.UserID(ctx)

	// 1) The product itself (same columns as the list + description, publisher).
	var p ProductDetail
	err := h.DB.QueryRow(ctx, `
		SELECT p.id, p.slug, p.name, p.type, p.platform, p.region, p.genres, p.image_url,
		       p.release_date::text, p.original_price_cents,
		       (SELECT MIN(price_cents) FROM offers WHERE product_id = p.id AND `+inStock+`) AS from_price_cents,
		       (SELECT COUNT(*) FROM offers WHERE product_id = p.id AND `+inStock+`) AS offer_count,
		       (SELECT COUNT(*) FROM wishlists WHERE product_id = p.id) AS wishlist_count,
		       p.description, p.publisher,
		       EXISTS (SELECT 1 FROM wishlists WHERE product_id = p.id AND user_id = $2) AS in_wishlist
		FROM products p
		WHERE p.slug = $1`, slug, userID,
	).Scan(
		&p.ID, &p.Slug, &p.Name, &p.Type, &p.Platform, &p.Region, &p.Genres, &p.ImageURL,
		&p.ReleaseDate, &p.OriginalPriceCents,
		&p.FromPriceCents, &p.OfferCount, &p.WishlistCount,
		&p.Description, &p.Publisher, &p.InWishlist,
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

	// 2) All its offers with seller info and stock (available keys).
	// Sold-out offers are still returned (stock = 0, the frontend can grey them out),
	// but listed after the in-stock ones; within each group cheapest first.
	rows, err := h.DB.Query(ctx, `
		SELECT o.id, o.price_cents, k.stock,
		       s.id, s.name, s.rating::float8, s.verified
		FROM offers o
		JOIN sellers s ON s.id = o.seller_id
		LEFT JOIN LATERAL (
		    SELECT COUNT(*) AS stock FROM keys
		    WHERE keys.offer_id = o.id AND keys.status = 'available'
		) k ON true
		WHERE o.product_id = $1
		ORDER BY k.stock = 0, o.price_cents, o.id`, p.ID)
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

// intParam parses an optional integer query parameter; empty means fallback.
func intParam(v string, fallback int) (int, error) {
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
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
