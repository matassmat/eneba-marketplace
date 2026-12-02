package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/matassmat/eneba-marketplace/backend/internal/middleware"
)

// WishlistHandler: all routes are behind RequireAuth, so a user id is always there.
type WishlistHandler struct {
	DB *pgxpool.Pool
}

// WishlistChange is the answer to add/remove: the new state, so the product
// page can update its heart and counter without reloading.
type WishlistChange struct {
	InWishlist    bool  `json:"in_wishlist"`
	WishlistCount int64 `json:"wishlist_count"`
}

// List handles GET /api/wishlist: my wishlisted products, newest first,
// in the same card JSON as the store (reuses productColumns + productFrom).
func (h *WishlistHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())
	products, err := queryProducts(r.Context(), h.DB,
		productColumns+productFrom+`
JOIN wishlists mine ON mine.product_id = p.id AND mine.user_id = $1
ORDER BY mine.created_at DESC, p.id`, userID)
	if err != nil {
		log.Printf("wishlist list: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, products)
}

// Add handles PUT /api/wishlist/{productId}.
// PUT because doing it twice has the same result as once:
// ON CONFLICT DO NOTHING skips the insert if the pair already exists
// (the primary key on (user_id, product_id) forbids duplicates).
func (h *WishlistHandler) Add(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())
	productID, ok := productIDParam(w, r)
	if !ok {
		return
	}

	_, err := h.DB.Exec(r.Context(),
		`INSERT INTO wishlists (user_id, product_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, productID)

	// 23503 = foreign_key_violation: no product (or user) with that id.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		log.Printf("wishlist add: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	h.respondWithCount(w, r, productID, true)
}

// Remove handles DELETE /api/wishlist/{productId}. Removing something that
// isn't there is not an error (same idea as PUT).
func (h *WishlistHandler) Remove(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())
	productID, ok := productIDParam(w, r)
	if !ok {
		return
	}
	if _, err := h.DB.Exec(r.Context(),
		`DELETE FROM wishlists WHERE user_id = $1 AND product_id = $2`, userID, productID); err != nil {
		log.Printf("wishlist remove: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	h.respondWithCount(w, r, productID, false)
}

func (h *WishlistHandler) respondWithCount(w http.ResponseWriter, r *http.Request, productID int64, in bool) {
	var count int64
	if err := h.DB.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM wishlists WHERE product_id = $1`, productID).Scan(&count); err != nil {
		log.Printf("wishlist count: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, WishlistChange{InWishlist: in, WishlistCount: count})
}

// productIDParam reads {productId} from the URL and checks it's a positive number.
func productIDParam(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("productId"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid product id")
		return 0, false
	}
	return id, true
}
