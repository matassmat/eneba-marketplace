package handlers

// Database tests for checkout, payments and orders.
//
// They need a SEPARATE, throw-away PostgreSQL database, because every test
// re-runs seed.sql, which deletes all data:
//
//	TEST_DATABASE_URL=postgres://... go test ./...
//
// Without TEST_DATABASE_URL these tests are skipped. Stripe is replaced by
// fakeGateway, and webhooks are signed with the stripe-go test helper, so no
// network or Stripe account is needed.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/matassmat/eneba-marketplace/backend/internal/auth"
	"github.com/matassmat/eneba-marketplace/backend/internal/middleware"
	"github.com/matassmat/eneba-marketplace/backend/internal/payments"
	"github.com/stripe/stripe-go/v87/webhook"
)

var (
	testDB        *pgxpool.Pool
	testSecret    = []byte("test-jwt-secret-that-is-long-enough!!")
	webhookSecret = "whsec_test"
)

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url != "" {
		// Safety: never wipe the real database by accident.
		if url == os.Getenv("DATABASE_URL") {
			fmt.Println("refusing to run: TEST_DATABASE_URL must not be the same as DATABASE_URL (tests delete all data)")
			os.Exit(1)
		}
		pool, err := pgxpool.New(context.Background(), url)
		if err != nil {
			fmt.Println("test db:", err)
			os.Exit(1)
		}
		// Create the tables: run every migration file (they can run again safely).
		files, _ := filepath.Glob("../../migrations/*.sql")
		sort.Strings(files)
		for _, f := range files {
			sql, _ := os.ReadFile(f)
			if _, err := pool.Exec(context.Background(), string(sql)); err != nil {
				fmt.Println(f, err)
				os.Exit(1)
			}
		}
		testDB = pool
	}
	os.Exit(m.Run())
}

// freshDB skips the test without a test database, otherwise resets the demo data.
func freshDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testDB == nil {
		t.Skip("TEST_DATABASE_URL not set")
	}
	seed, err := os.ReadFile("../../seed/seed.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec(context.Background(), string(seed)); err != nil {
		t.Fatal("seed:", err)
	}
	return testDB
}

// fakeGateway pretends to be Stripe (see payments.Gateway).
type fakeGateway struct {
	mu     sync.Mutex
	n      int
	closed map[string]bool
}

func (f *fakeGateway) CreateSession(_ context.Context, in payments.SessionInput) (payments.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	id := fmt.Sprintf("cs_test_%d_%d", in.OrderID, f.n)
	return payments.Session{ID: id, URL: "https://pay.example/" + id}, nil
}

func (f *fakeGateway) ExpireSession(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed == nil {
		f.closed = map[string]bool{}
	}
	if f.closed[id] {
		return errors.New("session is not open")
	}
	f.closed[id] = true
	return nil
}

func newCheckout(db *pgxpool.Pool) *CheckoutHandler {
	return &CheckoutHandler{DB: db, Payments: &fakeGateway{}, WebhookSecret: webhookSecret, FrontendURL: "http://localhost:5173"}
}

// call runs a handler like a real request from a logged-in user (0 = anonymous).
func call(t *testing.T, h http.HandlerFunc, userID int64, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, target, &buf)
	if userID > 0 {
		token, err := auth.NewToken(testSecret, userID, "test@example.com")
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		h = middleware.RequireAuth(testSecret, h)
	}
	rec := httptest.NewRecorder()
	// A ServeMux fills r.PathValue("...") from the pattern, like in main.go.
	mux := http.NewServeMux()
	mux.HandleFunc(method+" "+patternFor(target), h)
	mux.ServeHTTP(rec, req)
	return rec
}

func patternFor(target string) string {
	path := strings.SplitN(target, "?", 2)[0]
	if strings.HasPrefix(path, "/api/orders/by-session/") {
		return "/api/orders/by-session/{sessionId}"
	}
	return path
}

type checkoutResult struct {
	OrderID   int64  `json:"order_id"`
	SessionID string `json:"session_id"`
}

func checkout(t *testing.T, h *CheckoutHandler, userID, offerID, qty int64) (checkoutResult, int) {
	t.Helper()
	rec := call(t, h.Create, userID, "POST", "/api/checkout",
		map[string]any{"items": []map[string]any{{"offer_id": offerID, "quantity": qty}}})
	var res checkoutResult
	json.NewDecoder(rec.Body).Decode(&res)
	return res, rec.Code
}

// sendWebhook posts a Stripe event signed with `secret`, like Stripe would.
func sendWebhook(t *testing.T, h *CheckoutHandler, secret, eventType, sessionID string, orderID int64) int {
	t.Helper()
	payload := fmt.Sprintf(`{"id":"evt_%d","object":"event","api_version":"2025-03-31.basil","type":%q,`+
		`"data":{"object":{"id":%q,"object":"checkout.session","client_reference_id":"%d","payment_status":"paid"}}}`,
		time.Now().UnixNano(), eventType, sessionID, orderID)
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: []byte(payload), Secret: secret, Timestamp: time.Now()})
	req := httptest.NewRequest("POST", "/api/stripe/webhook", bytes.NewReader(signed.Payload))
	req.Header.Set("Stripe-Signature", signed.Header)
	rec := httptest.NewRecorder()
	h.Webhook(rec, req)
	return rec.Code
}

func queryInt(t *testing.T, db *pgxpool.Pool, sql string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func queryString(t *testing.T, db *pgxpool.Pool, sql string, args ...any) string {
	t.Helper()
	var s string
	if err := db.QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// offerWithStock returns an offer that has at least n available keys.
func offerWithStock(t *testing.T, db *pgxpool.Pool, n int) int64 {
	return queryInt(t, db, `SELECT o.id FROM offers o
		WHERE (SELECT COUNT(*) FROM keys k WHERE k.offer_id = o.id AND k.status = 'available') >= $1
		ORDER BY o.id LIMIT 1`, n)
}

func available(t *testing.T, db *pgxpool.Pool, offerID int64) int64 {
	return queryInt(t, db, `SELECT COUNT(*) FROM keys WHERE offer_id = $1 AND status = 'available'`, offerID)
}

// ---------------------------------------------------------------- tests

func TestCheckoutUsesDatabasePricesNotTheBrowsers(t *testing.T) {
	db := freshDB(t)
	h := newCheckout(db)
	offer := offerWithStock(t, db, 2)
	price := queryInt(t, db, `SELECT price_cents FROM offers WHERE id = $1`, offer)

	// The browser claims a price of 1 cent; it must be ignored.
	rec := call(t, h.Create, 1, "POST", "/api/checkout",
		map[string]any{"items": []map[string]any{{"offer_id": offer, "quantity": 2, "price_cents": 1}}})
	if rec.Code != http.StatusOK {
		t.Fatalf("checkout: %d %s", rec.Code, rec.Body)
	}
	var res checkoutResult
	json.NewDecoder(rec.Body).Decode(&res)

	total := queryInt(t, db, `SELECT total_cents FROM orders WHERE id = $1`, res.OrderID)
	if total != price*2 {
		t.Errorf("total = %d, want %d (database price x 2)", total, price*2)
	}
	if got := queryString(t, db, `SELECT status FROM orders WHERE id = $1`, res.OrderID); got != "pending" {
		t.Errorf("new order status = %q, want pending", got)
	}
}

func TestTwoBuyersCannotGetTheLastKey(t *testing.T) {
	db := freshDB(t)
	ctx := context.Background()
	for round := 0; round < 10; round++ {
		offer := offerWithStock(t, db, 1)
		// Leave exactly one available key on this offer.
		if _, err := db.Exec(ctx, `UPDATE keys SET status = 'sold' WHERE offer_id = $1 AND status = 'available'
			AND id <> (SELECT MIN(id) FROM keys WHERE offer_id = $1 AND status = 'available')`, offer); err != nil {
			t.Fatal(err)
		}

		// Two users try at the same moment.
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, errs[i] = reserveOrder(ctx, db, int64(i+1), []cartLine{{OfferID: offer, Quantity: 1}})
			}()
		}
		wg.Wait()

		winners := 0
		for _, err := range errs {
			if err == nil {
				winners++
			} else if !errors.Is(err, errNotEnoughStock) {
				t.Fatalf("round %d: unexpected error: %v", round, err)
			}
		}
		if winners != 1 {
			t.Fatalf("round %d: %d buyers got the last key, want exactly 1", round, winners)
		}
	}
}

func TestNotEnoughStockReservesNothing(t *testing.T) {
	db := freshDB(t)
	h := newCheckout(db)
	offer := offerWithStock(t, db, 1)
	before := available(t, db, offer)

	_, code := checkout(t, h, 1, offer, before+1) // one more than exists
	if code != http.StatusConflict {
		t.Fatalf("status %d, want 409", code)
	}
	if after := available(t, db, offer); after != before {
		t.Errorf("available keys changed %d -> %d; a failed checkout must reserve nothing", before, after)
	}
}

func TestOnlyTheSignedWebhookMarksAnOrderPaid(t *testing.T) {
	db := freshDB(t)
	h := newCheckout(db)
	res, _ := checkout(t, h, 1, offerWithStock(t, db, 1), 1)

	// Wrong secret = not from Stripe: rejected, order stays pending.
	if code := sendWebhook(t, h, "whsec_wrong", "checkout.session.completed", res.SessionID, res.OrderID); code != http.StatusBadRequest {
		t.Errorf("forged webhook: status %d, want 400", code)
	}
	if s := queryString(t, db, `SELECT status FROM orders WHERE id = $1`, res.OrderID); s != "pending" {
		t.Fatalf("after forged webhook status = %q, want pending", s)
	}

	// The real one, twice (Stripe may resend): paid once, keys sold.
	for range 2 {
		if code := sendWebhook(t, h, webhookSecret, "checkout.session.completed", res.SessionID, res.OrderID); code != http.StatusOK {
			t.Fatalf("webhook: status %d", code)
		}
	}
	if s := queryString(t, db, `SELECT status FROM orders WHERE id = $1`, res.OrderID); s != "paid" {
		t.Errorf("status = %q, want paid", s)
	}
	sold := queryInt(t, db, `SELECT COUNT(*) FROM keys k JOIN order_items oi ON oi.key_id = k.id
		WHERE oi.order_id = $1 AND k.status = 'sold'`, res.OrderID)
	if sold != 1 {
		t.Errorf("sold keys = %d, want 1", sold)
	}
}

func TestKeysAreHiddenUntilPaid(t *testing.T) {
	db := freshDB(t)
	h := newCheckout(db)
	orders := &OrderHandler{DB: db}
	res, _ := checkout(t, h, 1, offerWithStock(t, db, 1), 1)

	keyOf := func() *string {
		rec := call(t, orders.BySession, 1, "GET", "/api/orders/by-session/"+res.SessionID, nil)
		var o Order
		json.NewDecoder(rec.Body).Decode(&o)
		if len(o.Items) != 1 {
			t.Fatalf("by-session: %d %s", rec.Code, rec.Body)
		}
		return o.Items[0].KeyCode
	}
	if k := keyOf(); k != nil {
		t.Errorf("pending order shows key %q", *k)
	}
	sendWebhook(t, h, webhookSecret, "checkout.session.completed", res.SessionID, res.OrderID)
	if k := keyOf(); k == nil {
		t.Error("paid order shows no key")
	}
}

func TestCancelReleasesKeysAndTheyCanBeBoughtAgain(t *testing.T) {
	db := freshDB(t)
	h := newCheckout(db)
	offer := offerWithStock(t, db, 1)
	before := available(t, db, offer)
	res, _ := checkout(t, h, 1, offer, 1)
	key := queryInt(t, db, `SELECT key_id FROM order_items WHERE order_id = $1`, res.OrderID)

	rec := call(t, h.Cancel, 1, "POST", "/api/checkout/cancel", map[string]string{"session_id": res.SessionID})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"cancelled":true`) {
		t.Fatalf("cancel: %d %s", rec.Code, rec.Body)
	}
	if after := available(t, db, offer); after != before {
		t.Errorf("available after cancel = %d, want %d", after, before)
	}
	// The same key must be buyable again (the cancelled order let go of it).
	res2, code := checkout(t, h, 1, offer, 1)
	if code != http.StatusOK {
		t.Fatalf("buy again: status %d", code)
	}
	if again := queryInt(t, db, `SELECT key_id FROM order_items WHERE order_id = $1`, res2.OrderID); again != key {
		t.Errorf("got key %d, want the released key %d", again, key)
	}
}

func TestOtherUsersCannotSeeOrCancelMyOrder(t *testing.T) {
	db := freshDB(t)
	h := newCheckout(db)
	orders := &OrderHandler{DB: db}
	res, _ := checkout(t, h, 1, offerWithStock(t, db, 1), 1) // user 1's order

	if rec := call(t, orders.BySession, 2, "GET", "/api/orders/by-session/"+res.SessionID, nil); rec.Code != http.StatusNotFound {
		t.Errorf("user 2 reading user 1's order: status %d, want 404", rec.Code)
	}
	rec := call(t, h.Cancel, 2, "POST", "/api/checkout/cancel", map[string]string{"session_id": res.SessionID})
	if !strings.Contains(rec.Body.String(), `"cancelled":false`) {
		t.Errorf("user 2 cancelling user 1's order: %s", rec.Body)
	}
	if s := queryString(t, db, `SELECT status FROM orders WHERE id = $1`, res.OrderID); s != "pending" {
		t.Errorf("order status = %q, want still pending", s)
	}
}

func TestNewCheckoutClosesMyOlderUnpaidCheckout(t *testing.T) {
	db := freshDB(t)
	h := newCheckout(db)
	offer := offerWithStock(t, db, 1)
	all := available(t, db, offer)

	first, _ := checkout(t, h, 1, offer, all) // hold every key of the offer
	second, code := checkout(t, h, 1, offer, all)
	if code != http.StatusOK {
		t.Fatalf("second checkout by the same user: status %d, want 200", code)
	}
	if s := queryString(t, db, `SELECT status FROM orders WHERE id = $1`, first.OrderID); s != "cancelled" {
		t.Errorf("first order = %q, want cancelled", s)
	}
	if s := queryString(t, db, `SELECT status FROM orders WHERE id = $1`, second.OrderID); s != "pending" {
		t.Errorf("second order = %q, want pending", s)
	}
	// Another user still can't take keys that are in an open checkout.
	if _, code := checkout(t, h, 2, offer, 1); code != http.StatusConflict {
		t.Errorf("other user: status %d, want 409", code)
	}
}

func TestExpiredReservationsGoBackOnSale(t *testing.T) {
	db := freshDB(t)
	h := newCheckout(db)
	ctx := context.Background()
	res, _ := checkout(t, h, 1, offerWithStock(t, db, 1), 1)

	backdate := func(minutes int) {
		if _, err := db.Exec(ctx, `UPDATE keys SET reserved_at = now() - make_interval(mins => $2)
			WHERE id IN (SELECT key_id FROM order_items WHERE order_id = $1)`, res.OrderID, minutes); err != nil {
			t.Fatal(err)
		}
	}

	backdate(29) // Stripe's page could still be paid: keep it
	if n, _ := ReleaseExpiredReservations(ctx, db); n != 0 {
		t.Errorf("released %d orders at 29 minutes, want 0", n)
	}
	backdate(36) // 30 min + 5 min grace passed
	if n, _ := ReleaseExpiredReservations(ctx, db); n != 1 {
		t.Errorf("released %d orders at 36 minutes, want 1", n)
	}
	if s := queryString(t, db, `SELECT status FROM orders WHERE id = $1`, res.OrderID); s != "cancelled" {
		t.Errorf("status = %q, want cancelled", s)
	}
}

func TestProductListRejectsBadInputAndTreatsWildcardsLiterally(t *testing.T) {
	db := freshDB(t)
	h := &ProductHandler{DB: db}
	for _, target := range []string{
		"/api/products?max_price=99999999999",
		"/api/products?min_price=-1",
		"/api/products?page=9223372036854775807",
		"/api/products?search=" + strings.Repeat("a", 101),
	} {
		if rec := call(t, h.List, 0, "GET", target, nil); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", target[:40], rec.Code)
		}
	}
	for search, want := range map[string]int64{"%25": 0, "_": 0, "witchr": 1} {
		rec := call(t, h.List, 0, "GET", "/api/products?search="+search, nil)
		var page ProductPage
		json.NewDecoder(rec.Body).Decode(&page)
		if page.Total != want {
			t.Errorf("search %q: %d results, want %d", search, page.Total, want)
		}
	}
}

func TestSearchFindsAliasesTyposAndPlatforms(t *testing.T) {
	db := freshDB(t)
	h := &ProductHandler{DB: db}
	firstResult := func(search string) (string, int64) {
		rec := call(t, h.List, 0, "GET", "/api/products?search="+search, nil)
		var page ProductPage
		json.NewDecoder(rec.Body).Decode(&page)
		if len(page.Items) == 0 {
			return "", 0
		}
		return page.Items[0].Name, page.Total
	}
	for search, want := range map[string]string{
		"gta":            "Grand Theft Auto V", // alias
		"gta%205":        "Grand Theft Auto V", // alias with a space
		"rdr2":           "Red Dead Redemption 2",
		"hogwrts":        "Hogwarts Legacy", // typo
		"witchr":         "The Witcher 3: Wild Hunt",
		"harry%20potter": "Hogwarts Legacy",
	} {
		if got, _ := firstResult(search); got != want {
			t.Errorf("search %q: first result %q, want %q", search, got, want)
		}
	}
	// Platform is searchable: "steam" finds the Steam games, not only gift cards.
	steamProducts := queryInt(t, db, `SELECT COUNT(*) FROM products WHERE platform = 'Steam'`)
	if _, total := firstResult("steam"); total < steamProducts {
		t.Errorf(`search "steam": %d results, want at least %d`, total, steamProducts)
	}
	// Unrelated words must not match random products.
	for _, search := range []string{"zelda", "minecraft", "fifa"} {
		if got, total := firstResult(search); total != 0 {
			t.Errorf("search %q: %d results (first %q), want 0", search, total, got)
		}
	}
}
