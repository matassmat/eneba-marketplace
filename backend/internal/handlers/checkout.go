package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/matassmat/eneba-marketplace/backend/internal/middleware"
	"github.com/matassmat/eneba-marketplace/backend/internal/payments"
	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

// CheckoutHandler: start a payment, cancel it, and receive Stripe's webhook.
type CheckoutHandler struct {
	DB            *pgxpool.Pool
	Payments      payments.Gateway // nil = Stripe not configured
	WebhookSecret string           // "" = Stripe not configured
	FrontendURL   string           // e.g. https://my-app.vercel.app
}

// Limits for one checkout.
const (
	maxCartLines    = 20
	maxLineQuantity = 10
)

const paymentsNotConfigured = "Payments are not configured"

type checkoutRequest struct {
	Items []struct {
		OfferID  int64 `json:"offer_id"`
		Quantity int64 `json:"quantity"`
	} `json:"items"`
}

// Create handles POST /api/checkout (login required).
// Body: {"items":[{"offer_id":12,"quantity":2}]}. Only ids and quantities are
// read; prices and stock are checked by the backend itself.
func (h *CheckoutHandler) Create(w http.ResponseWriter, r *http.Request) {
	if h.Payments == nil {
		writeError(w, http.StatusServiceUnavailable, paymentsNotConfigured)
		return
	}
	userID, _ := middleware.UserID(r.Context())

	lines, ok := readCart(w, r)
	if !ok {
		return
	}

	// Free reservations of abandoned payments first, so their keys count as available.
	if _, err := ReleaseExpiredReservations(r.Context(), h.DB); err != nil {
		log.Printf("checkout cleanup: %v", err)
	}

	var email string
	if err := h.DB.QueryRow(r.Context(), `SELECT email FROM users WHERE id = $1`, userID).Scan(&email); err != nil {
		writeError(w, http.StatusUnauthorized, "login required") // user was deleted
		return
	}

	// A user who starts a new checkout has given up on any older unpaid one
	// (e.g. reopened the cart instead of pressing Stripe's back arrow). Close
	// those first, otherwise their keys look "sold out" to the same user.
	// This also means one user can hold at most one checkout's worth of keys.
	h.closeOwnPendingOrders(r, userID)

	res, err := reserveOrder(r.Context(), h.DB, userID, lines)
	if errors.Is(err, errNotEnoughStock) {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":    "Some items are no longer available in the requested quantity",
			"problems": res.Problems,
		})
		return
	}
	if err != nil {
		log.Printf("checkout reserve: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	// The keys are reserved now. Create the Stripe payment page for them.
	orderID := res.OrderID
	in := payments.SessionInput{
		OrderID:    orderID,
		Email:      email,
		SuccessURL: h.FrontendURL + "/checkout/success?session_id={CHECKOUT_SESSION_ID}",
		CancelURL:  h.FrontendURL + "/cart?cancelled={CHECKOUT_SESSION_ID}",
		ExpiresAt:  time.Now().Add(ReservationTTL),
	}
	for _, l := range res.Lines {
		in.Lines = append(in.Lines, payments.Line{
			Name:           l.ProductName + " (seller: " + l.SellerName + ")",
			ImageURL:       l.ImageURL,
			UnitAmountCent: l.PriceCents,
			Quantity:       l.Quantity,
		})
	}

	session, err := h.Payments.CreateSession(r.Context(), in)
	if err != nil {
		// Stripe didn't work: give the keys back right away.
		log.Printf("checkout stripe create (order %d): %v", orderID, err)
		if cerr := cancelOrder(r.Context(), h.DB, orderID); cerr != nil {
			log.Printf("checkout cancel after stripe error (order %d): %v", orderID, cerr)
		}
		writeError(w, http.StatusBadGateway, "Payment provider unavailable, please try again")
		return
	}

	if _, err := h.DB.Exec(r.Context(),
		`UPDATE orders SET stripe_session_id = $1 WHERE id = $2`, session.ID, orderID); err != nil {
		// Not fatal: the webhook also finds the order by its id (client_reference_id).
		log.Printf("checkout save session id (order %d): %v", orderID, err)
	}

	writeJSON(w, http.StatusOK, map[string]any{"checkout_url": session.URL, "order_id": orderID, "session_id": session.ID})
}

// closeOwnPendingOrders cancels the user's older unpaid orders. For each one
// the Stripe page is closed FIRST; only if that works (= it can no longer be
// paid) are the keys released. If Stripe refuses (e.g. it was just paid), the
// order is left alone and the webhook will finish it.
func (h *CheckoutHandler) closeOwnPendingOrders(r *http.Request, userID int64) {
	rows, err := h.DB.Query(r.Context(),
		`SELECT id, COALESCE(stripe_session_id, '') FROM orders WHERE user_id = $1 AND status = 'pending'`, userID)
	if err != nil {
		log.Printf("checkout: list pending orders: %v", err)
		return
	}
	type pending struct {
		id        int64
		sessionID string
	}
	orders, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (pending, error) {
		var p pending
		return p, row.Scan(&p.id, &p.sessionID)
	})
	if err != nil {
		log.Printf("checkout: read pending orders: %v", err)
		return
	}

	for _, o := range orders {
		// No session id = Stripe never created a page for it, nothing can be paid.
		if o.sessionID != "" {
			if err := h.Payments.ExpireSession(r.Context(), o.sessionID); err != nil {
				log.Printf("checkout: keep pending order %d, stripe expire failed: %v", o.id, err)
				continue
			}
		}
		if err := cancelOrder(r.Context(), h.DB, o.id); err != nil {
			log.Printf("checkout: cancel old pending order %d: %v", o.id, err)
		}
	}
}

// Cancel handles POST /api/checkout/cancel {"session_id": "cs_..."} (login
// required): the buyer came back from Stripe without paying. We close the
// Stripe page FIRST; only if that works (= it can't be paid anymore) the keys
// go back on sale. If Stripe says no (e.g. it was paid meanwhile), nothing changes.
func (h *CheckoutHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	if h.Payments == nil {
		writeError(w, http.StatusServiceUnavailable, paymentsNotConfigured)
		return
	}
	userID, _ := middleware.UserID(r.Context())

	var body struct {
		SessionID string `json:"session_id"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.SessionID == "" {
		writeError(w, http.StatusBadRequest, "session_id is required")
		return
	}

	// Only MY order, and only while it's still pending.
	var orderID int64
	err := h.DB.QueryRow(r.Context(), `
		SELECT id FROM orders
		WHERE stripe_session_id = $1 AND user_id = $2 AND status = 'pending'`,
		body.SessionID, userID).Scan(&orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusOK, map[string]bool{"cancelled": false}) // already paid/cancelled, or not mine
		return
	}
	if err != nil {
		log.Printf("checkout cancel lookup: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	if err := h.Payments.ExpireSession(r.Context(), body.SessionID); err != nil {
		log.Printf("checkout cancel: stripe expire %s: %v", body.SessionID, err)
		writeError(w, http.StatusConflict, "This payment can no longer be cancelled")
		return
	}
	if err := cancelOrder(r.Context(), h.DB, orderID); err != nil {
		log.Printf("checkout cancel order %d: %v", orderID, err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"cancelled": true})
}

// checkoutSessionEvent: the few fields of a Checkout Session we need. Reading
// only these from the raw JSON works with any Stripe API version.
type checkoutSessionEvent struct {
	ID                string `json:"id"`
	ClientReferenceID string `json:"client_reference_id"` // our order id
	PaymentStatus     string `json:"payment_status"`      // "paid", "unpaid", ...
}

// Webhook handles POST /api/stripe/webhook. Stripe calls it; NO login, but
// every request must carry a valid "Stripe-Signature" made with our webhook
// secret, so nobody else can mark orders as paid.
// This is the ONLY place where an order becomes paid.
func (h *CheckoutHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	if h.WebhookSecret == "" {
		writeError(w, http.StatusServiceUnavailable, paymentsNotConfigured)
		return
	}

	// The signature is computed over the exact raw bytes, so read them as-is.
	payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
	if err != nil {
		writeError(w, http.StatusBadRequest, "cannot read body")
		return
	}

	event, err := webhook.ConstructEventWithOptions(payload, r.Header.Get("Stripe-Signature"), h.WebhookSecret,
		webhook.ConstructEventOptions{
			// stripe-go normally rejects events from a different Stripe API
			// version (an account's default may be older). We only read a few
			// stable fields ourselves (see checkoutSessionEvent), so allow it.
			// The SIGNATURE and the timestamp (max 5 min old) are still checked.
			IgnoreAPIVersionMismatch: true,
		})
	if err != nil {
		log.Printf("stripe webhook rejected: %v", err)
		writeError(w, http.StatusBadRequest, "invalid signature")
		return
	}

	switch event.Type {
	case stripe.EventTypeCheckoutSessionCompleted, stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded:
		session, orderID, ok := parseSessionEvent(event)
		if !ok {
			break
		}
		if session.PaymentStatus != "paid" {
			break // e.g. a slow bank transfer that isn't paid yet; wait for async_payment_succeeded
		}
		if err := markOrderPaid(r.Context(), h.DB, orderID, session.ID); err != nil {
			log.Printf("stripe webhook mark paid (order %d): %v", orderID, err)
			// 500 -> Stripe retries the event later.
			writeError(w, http.StatusInternalServerError, "database error")
			return
		}
		log.Printf("stripe webhook: order %d paid", orderID)

	case stripe.EventTypeCheckoutSessionExpired, stripe.EventTypeCheckoutSessionAsyncPaymentFailed:
		_, orderID, ok := parseSessionEvent(event)
		if !ok {
			break
		}
		if err := cancelOrder(r.Context(), h.DB, orderID); err != nil {
			log.Printf("stripe webhook cancel (order %d): %v", orderID, err)
			writeError(w, http.StatusInternalServerError, "database error")
			return
		}
		log.Printf("stripe webhook: order %d cancelled (%s)", orderID, event.Type)
	}

	// 200 tells Stripe "received". Other event types are simply ignored.
	writeJSON(w, http.StatusOK, map[string]bool{"received": true})
}

// parseSessionEvent reads the session and our order id from an event.
func parseSessionEvent(event stripe.Event) (checkoutSessionEvent, int64, bool) {
	var s checkoutSessionEvent
	if event.Data == nil || json.Unmarshal(event.Data.Raw, &s) != nil {
		log.Printf("stripe webhook: cannot read session from event %s", event.ID)
		return s, 0, false
	}
	orderID, err := strconv.ParseInt(s.ClientReferenceID, 10, 64)
	if err != nil || orderID <= 0 {
		log.Printf("stripe webhook: session %s has no order id (not created by this shop?)", s.ID)
		return s, 0, false
	}
	return s, orderID, true
}

// readCart parses and validates the checkout body (limits, no duplicates).
func readCart(w http.ResponseWriter, r *http.Request) ([]cartLine, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req checkoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return nil, false
	}
	if len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Your cart is empty")
		return nil, false
	}
	if len(req.Items) > maxCartLines {
		writeError(w, http.StatusBadRequest, "Too many different items (max 20)")
		return nil, false
	}

	seen := map[int64]bool{}
	lines := make([]cartLine, 0, len(req.Items))
	for _, it := range req.Items {
		if it.OfferID <= 0 || it.Quantity < 1 || it.Quantity > maxLineQuantity {
			writeError(w, http.StatusBadRequest, "Each item needs a valid offer and a quantity from 1 to 10")
			return nil, false
		}
		if seen[it.OfferID] {
			writeError(w, http.StatusBadRequest, "The same offer appears twice in the cart")
			return nil, false
		}
		seen[it.OfferID] = true
		lines = append(lines, cartLine{OfferID: it.OfferID, Quantity: it.Quantity})
	}
	return lines, true
}
