package handlers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/matassmat/eneba-marketplace/backend/internal/middleware"
)

// OrderHandler serves the logged-in user's order history.
type OrderHandler struct {
	DB *pgxpool.Pool
}

// Order is one order with its items.
type Order struct {
	ID         int64       `json:"id"`
	Status     string      `json:"status"` // pending | paid | cancelled
	TotalCents int64       `json:"total_cents"`
	CreatedAt  time.Time   `json:"created_at"`
	Items      []OrderItem `json:"items"`
}

// OrderItem is one bought key. KeyCode is only filled for PAID orders.
type OrderItem struct {
	ID          int64   `json:"id"`
	OfferID     int64   `json:"offer_id"` // lets the frontend remove exactly this offer from the cart
	ProductSlug string  `json:"product_slug"`
	ProductName string  `json:"product_name"`
	ImageURL    string  `json:"image_url"`
	SellerName  string  `json:"seller_name"`
	PriceCents  int64   `json:"price_cents"`
	KeyCode     *string `json:"key_code"` // null until paid / key assigned
}

// List handles GET /api/orders (behind RequireAuth): my orders, newest first.
func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())
	orders, err := h.load(r.Context(), userID, "")
	if err != nil {
		log.Printf("orders: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	// Personal data: browsers and proxies must not store it.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, orders)
}

// BySession handles GET /api/orders/by-session/{sessionId} (behind RequireAuth):
// the order of one Stripe payment. The success page polls it until the webhook
// has marked the order paid. Only finds MY orders.
func (h *OrderHandler) BySession(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())
	sessionID := r.PathValue("sessionId")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "session id is required")
		return
	}
	orders, err := h.load(r.Context(), userID, sessionID)
	if err != nil {
		log.Printf("order by session: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if len(orders) == 0 {
		writeError(w, http.StatusNotFound, "order not found")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, orders[0])
}

// load returns the user's orders with their items, newest first.
// sessionID "" = all orders; otherwise only the order of that Stripe session.
//
// One query: every item row also carries its order's columns. Rows come
// sorted by order, so we group them in Go: a new order starts whenever the
// order id changes. "o.user_id = $1" keeps other users' orders (and keys)
// private; the CASE only reveals key codes of PAID orders.
func (h *OrderHandler) load(ctx context.Context, userID int64, sessionID string) ([]Order, error) {
	rows, err := h.DB.Query(ctx, `
		SELECT o.id, o.status, o.total_cents, o.created_at,
		       oi.id, oi.offer_id, p.slug, p.name, p.image_url, s.name, oi.price_cents,
		       CASE WHEN o.status = 'paid' THEN k.code END AS key_code
		FROM orders o
		JOIN order_items oi ON oi.order_id = o.id
		JOIN offers of ON of.id = oi.offer_id
		JOIN products p ON p.id = of.product_id
		JOIN sellers s ON s.id = of.seller_id
		LEFT JOIN keys k ON k.id = oi.key_id
		WHERE o.user_id = $1 AND ($2 = '' OR o.stripe_session_id = $2)
		ORDER BY o.created_at DESC, o.id DESC, oi.id`, userID, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []Order{}
	for rows.Next() {
		var o Order
		var it OrderItem
		if err := rows.Scan(&o.ID, &o.Status, &o.TotalCents, &o.CreatedAt,
			&it.ID, &it.OfferID, &it.ProductSlug, &it.ProductName, &it.ImageURL, &it.SellerName, &it.PriceCents,
			&it.KeyCode); err != nil {
			return nil, err
		}
		if len(orders) == 0 || orders[len(orders)-1].ID != o.ID {
			o.Items = []OrderItem{}
			orders = append(orders, o)
		}
		last := &orders[len(orders)-1]
		last.Items = append(last.Items, it)
	}
	return orders, rows.Err()
}
