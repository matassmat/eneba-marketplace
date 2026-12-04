// Package payments talks to the payment provider (Stripe Checkout).
//
// The checkout code only uses the small Gateway interface below. The real
// implementation uses the official stripe-go library; a test can use a fake
// with the same two methods, without network or Stripe account.
package payments

import (
	"context"
	"strconv"
	"time"

	"github.com/stripe/stripe-go/v87"
)

// Gateway is everything checkout needs from the payment provider.
type Gateway interface {
	// CreateSession creates a hosted payment page and returns its id and URL.
	CreateSession(ctx context.Context, in SessionInput) (Session, error)
	// ExpireSession closes an open payment page so it can no longer be paid.
	ExpireSession(ctx context.Context, sessionID string) error
}

// SessionInput describes one payment. All amounts come from OUR database.
type SessionInput struct {
	OrderID    int64
	Email      string
	Lines      []Line
	SuccessURL string // may contain {CHECKOUT_SESSION_ID}; Stripe fills in the id
	CancelURL  string
	ExpiresAt  time.Time
}

// Line is one row on the payment page: a product from one seller.
type Line struct {
	Name           string
	ImageURL       string
	UnitAmountCent int64
	Quantity       int64
}

// Session is what the provider returns.
type Session struct {
	ID  string // cs_test_...
	URL string // https://checkout.stripe.com/...
}

// Stripe implements Gateway with the official stripe-go client.
type Stripe struct {
	client *stripe.Client
}

// NewStripe creates the real gateway from a secret key (sk_test_...).
func NewStripe(secretKey string) *Stripe {
	return &Stripe{client: stripe.NewClient(secretKey)}
}

// CreateSession creates a Stripe Checkout Session in "payment" mode.
func (s *Stripe) CreateSession(ctx context.Context, in SessionInput) (Session, error) {
	orderID := strconv.FormatInt(in.OrderID, 10)
	params := &stripe.CheckoutSessionCreateParams{
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String(in.SuccessURL),
		CancelURL:  stripe.String(in.CancelURL),
		// Stripe refuses to take payment after this moment and then sends
		// "checkout.session.expired", which puts the reserved keys back on sale.
		ExpiresAt:         stripe.Int64(in.ExpiresAt.Unix()),
		ClientReferenceID: stripe.String(orderID), // lets the webhook find our order
		CustomerEmail:     stripe.String(in.Email),
	}
	params.AddMetadata("order_id", orderID)

	for _, line := range in.Lines {
		product := &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{
			Name: stripe.String(line.Name),
		}
		if line.ImageURL != "" {
			product.Images = []*string{stripe.String(line.ImageURL)}
		}
		params.LineItems = append(params.LineItems, &stripe.CheckoutSessionCreateLineItemParams{
			// price_data = an ad-hoc price for this payment only. The amount is
			// our database price, never something the browser sent.
			PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
				Currency:    stripe.String("eur"),
				UnitAmount:  stripe.Int64(line.UnitAmountCent),
				ProductData: product,
			},
			Quantity: stripe.Int64(line.Quantity),
		})
	}

	session, err := s.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return Session{}, err
	}
	return Session{ID: session.ID, URL: session.URL}, nil
}

// ExpireSession closes an open Checkout Session (Stripe then sends
// "checkout.session.expired"). It fails if the session was already paid.
func (s *Stripe) ExpireSession(ctx context.Context, sessionID string) error {
	_, err := s.client.V1CheckoutSessions.Expire(ctx, sessionID, &stripe.CheckoutSessionExpireParams{})
	return err
}
