package handlers

import (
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

	// One query: every item row also carries its order's columns. Rows come
	// sorted by order, so we can group them in Go: a new order starts whenever
	// the order id changes. "WHERE o.user_id = $1" is what keeps other users'
	// orders (and keys) private.
	rows, err := h.DB.Query(r.Context(), `
		SELECT o.id, o.status, o.total_cents, o.created_at,
		       oi.id, p.slug, p.name, p.image_url, s.name, oi.price_cents,
		       CASE WHEN o.status = 'paid' THEN k.code END AS key_code
		FROM orders o
		JOIN order_items oi ON oi.order_id = o.id
		JOIN offers of ON of.id = oi.offer_id
		JOIN products p ON p.id = of.product_id
		JOIN sellers s ON s.id = of.seller_id
		LEFT JOIN keys k ON k.id = oi.key_id
		WHERE o.user_id = $1
		ORDER BY o.created_at DESC, o.id DESC, oi.id`, userID)
	if err != nil {
		log.Printf("orders: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	orders := []Order{}
	for rows.Next() {
		var o Order
		var it OrderItem
		if err := rows.Scan(&o.ID, &o.Status, &o.TotalCents, &o.CreatedAt,
			&it.ID, &it.ProductSlug, &it.ProductName, &it.ImageURL, &it.SellerName, &it.PriceCents,
			&it.KeyCode); err != nil {
			log.Printf("scan order: %v", err)
			writeError(w, http.StatusInternalServerError, "database error")
			return
		}
		if len(orders) == 0 || orders[len(orders)-1].ID != o.ID {
			o.Items = []OrderItem{}
			orders = append(orders, o)
		}
		last := &orders[len(orders)-1]
		last.Items = append(last.Items, it)
	}
	if err := rows.Err(); err != nil {
		log.Printf("orders rows: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	// Personal data: browsers and proxies must not store it.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, orders)
}
