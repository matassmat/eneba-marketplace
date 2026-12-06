package handlers

// Database side of checkout: reserving keys, and the three ways a pending
// order can end (paid, cancelled, expired). Every function uses ONE
// transaction, so an order and its keys always change together.
//
// Key life cycle:   available --reserve--> reserved --paid--> sold
//                                              \--cancel/expire--> available

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReservationTTL = how long keys stay reserved for one payment. Stripe's
// minimum lifetime for a payment page is 30 minutes, so the keys must stay
// reserved at least that long (otherwise someone could pay for keys that
// were already sold to somebody else).
const ReservationTTL = 30 * time.Minute

// releaseGrace is extra time before the cleanup frees keys on its own, so
// Stripe's expiry has surely passed and nobody can still pay.
const releaseGrace = 5 * time.Minute

// cartLine is one validated cart row: which offer and how many keys.
type cartLine struct {
	OfferID  int64
	Quantity int64
}

// stockProblem tells the frontend which offers don't have enough keys.
type stockProblem struct {
	OfferID   int64 `json:"offer_id"`
	Available int64 `json:"available"` // how many could be reserved right now (0 = sold out / gone)
}

// reservedLine is a cart line after reservation, with OUR database price.
type reservedLine struct {
	OfferID     int64
	Quantity    int64
	PriceCents  int64
	ProductName string
	SellerName  string
	ImageURL    string
}

// reservation is what reserveOrder returns.
type reservation struct {
	OrderID    int64
	TotalCents int64
	Lines      []reservedLine
	Problems   []stockProblem // filled only together with errNotEnoughStock
}

// errNotEnoughStock is returned with the list of problems; nothing was reserved.
var errNotEnoughStock = errors.New("not enough stock")

// reserveOrder reserves keys for every cart line and creates a pending order.
// It ignores any price from the browser: prices are read from the offers table.
// If ANY line lacks keys, the whole transaction is rolled back (nothing stays
// reserved) and the problems are returned.
func reserveOrder(ctx context.Context, db *pgxpool.Pool, userID int64, lines []cartLine) (reservation, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return reservation{}, err
	}
	defer tx.Rollback(ctx) // no-op after a successful Commit

	var (
		result   []reservedLine
		problems []stockProblem
		keyIDs   []int64 // reserved key ids, in the same order as keyOffer/keyPrice
		keyOffer []int64
		keyPrice []int64
		total    int64
	)

	for _, line := range lines {
		// 1) Current price and names from the database.
		var rl reservedLine
		err := tx.QueryRow(ctx, `
			SELECT o.id, o.price_cents, p.name, s.name, p.image_url
			FROM offers o
			JOIN products p ON p.id = o.product_id
			JOIN sellers s ON s.id = o.seller_id
			WHERE o.id = $1`, line.OfferID,
		).Scan(&rl.OfferID, &rl.PriceCents, &rl.ProductName, &rl.SellerName, &rl.ImageURL)
		if errors.Is(err, pgx.ErrNoRows) {
			problems = append(problems, stockProblem{OfferID: line.OfferID, Available: 0})
			continue
		}
		if err != nil {
			return reservation{}, err
		}

		// 2) Reserve keys. FOR UPDATE locks the chosen rows until the end of
		// this transaction; SKIP LOCKED makes a second buyer (at the same
		// moment) skip keys someone else is reserving instead of waiting, so
		// two buyers can never get the same key.
		rows, err := tx.Query(ctx, `
			WITH picked AS (
			    SELECT id FROM keys
			    WHERE offer_id = $1 AND status = 'available'
			    ORDER BY id
			    LIMIT $2
			    FOR UPDATE SKIP LOCKED
			)
			UPDATE keys SET status = 'reserved', reserved_at = now()
			FROM picked
			WHERE keys.id = picked.id
			RETURNING keys.id`, line.OfferID, line.Quantity)
		if err != nil {
			return reservation{}, err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil {
			return reservation{}, err
		}
		if int64(len(ids)) < line.Quantity {
			problems = append(problems, stockProblem{OfferID: line.OfferID, Available: int64(len(ids))})
			continue
		}

		rl.Quantity = line.Quantity
		result = append(result, rl)
		total += rl.PriceCents * rl.Quantity
		for _, id := range ids {
			keyIDs = append(keyIDs, id)
			keyOffer = append(keyOffer, rl.OfferID)
			keyPrice = append(keyPrice, rl.PriceCents)
		}
	}

	if len(problems) > 0 {
		return reservation{Problems: problems}, errNotEnoughStock // deferred Rollback undoes the reservations
	}

	// 3) The order (pending until Stripe confirms) and one item per key.
	// The key is linked now, but /api/orders only shows key codes of PAID orders.
	var orderID int64
	if err := tx.QueryRow(ctx,
		`INSERT INTO orders (user_id, total_cents, status) VALUES ($1, $2, 'pending') RETURNING id`,
		userID, total).Scan(&orderID); err != nil {
		return reservation{}, err
	}
	// unnest turns the three arrays into rows: (key, offer, price), (key, offer, price), ...
	if _, err := tx.Exec(ctx, `
		INSERT INTO order_items (order_id, offer_id, price_cents, key_id)
		SELECT $1, offer_id, price_cents, key_id
		FROM unnest($2::bigint[], $3::bigint[], $4::bigint[]) AS t(key_id, offer_id, price_cents)`,
		orderID, keyIDs, keyOffer, keyPrice); err != nil {
		return reservation{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return reservation{}, err
	}
	return reservation{OrderID: orderID, TotalCents: total, Lines: result}, nil
}

// markOrderPaid is called ONLY from the Stripe webhook: the order becomes paid
// and its reserved keys become sold (= delivered: /api/orders now shows them).
// It is safe to call twice (Stripe may resend an event): the second call finds
// no pending order and changes nothing.
func markOrderPaid(ctx context.Context, db *pgxpool.Pool, orderID int64, sessionID string) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// The session id must match (or not be saved yet, if saving it failed).
	tag, err := tx.Exec(ctx, `
		UPDATE orders SET status = 'paid', stripe_session_id = $2
		WHERE id = $1 AND status = 'pending'
		  AND (stripe_session_id IS NULL OR stripe_session_id = $2)`, orderID, sessionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		// Already paid (repeated event) -> fine. Cancelled -> the buyer paid
		// for keys we already released: needs a manual refund (not automated yet).
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, orderID).Scan(&status)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			log.Printf("stripe webhook: paid session %s for unknown order %d", sessionID, orderID)
		case err != nil:
			return err
		case status == "cancelled":
			log.Printf("REFUND NEEDED: payment received for cancelled order %d (session %s)", orderID, sessionID)
		}
		return nil
	}

	if _, err := tx.Exec(ctx, `
		UPDATE keys SET status = 'sold', reserved_at = NULL
		WHERE id IN (SELECT key_id FROM order_items WHERE order_id = $1)
		  AND status = 'reserved'`, orderID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// cancelOrder ends a PENDING order: order -> cancelled, its keys -> available.
// Used for: Stripe "expired" webhook, the buyer pressing back, a failed Stripe
// call, and the cleanup. Safe to call twice (only pending orders change).
func cancelOrder(ctx context.Context, db *pgxpool.Pool, orderID int64) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `UPDATE orders SET status = 'cancelled' WHERE id = $1 AND status = 'pending'`, orderID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil // not pending anymore: nothing to do
	}
	if err := releaseOrderKeys(ctx, tx, orderID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// releaseOrderKeys puts an order's reserved keys back on sale and unlinks
// them from its items. Unlinking matters: order_items.key_id is UNIQUE, so a
// key still linked to this cancelled order could never be bought again.
func releaseOrderKeys(ctx context.Context, tx pgx.Tx, orderID int64) error {
	if _, err := tx.Exec(ctx, `
		UPDATE keys SET status = 'available', reserved_at = NULL
		WHERE id IN (SELECT key_id FROM order_items WHERE order_id = $1)
		  AND status = 'reserved'`, orderID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE order_items SET key_id = NULL WHERE order_id = $1`, orderID)
	return err
}

// ReleaseExpiredReservations is the safety net for lost webhooks (server
// asleep, Stripe CLI not running...). It cancels pending orders whose keys
// have been reserved longer than ReservationTTL + releaseGrace.
// Runs every minute from main.go and before every checkout.
func ReleaseExpiredReservations(ctx context.Context, db *pgxpool.Pool) (int, error) {
	cutoff := time.Now().Add(-(ReservationTTL + releaseGrace))
	rows, err := db.Query(ctx, `
		SELECT DISTINCT oi.order_id
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN keys k ON k.id = oi.key_id
		WHERE o.status = 'pending' AND k.status = 'reserved' AND k.reserved_at < $1`, cutoff)
	if err != nil {
		return 0, err
	}
	orderIDs, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return 0, err
	}
	for _, id := range orderIDs {
		if err := cancelOrder(ctx, db, id); err != nil {
			return 0, fmt.Errorf("cancel expired order %d: %w", id, err)
		}
	}
	return len(orderIDs), nil
}
