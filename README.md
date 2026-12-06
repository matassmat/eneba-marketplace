# eneba-marketplace
Eneba internship homework task

## Possible improvements

### Auth token in an httpOnly cookie (needs one shared domain)
Right now the login token (JWT) is stored in the browser's `localStorage` and sent
in the `Authorization: Bearer <token>` header.

- **Why:** the frontend (Vercel) and the API (Render) run on different domains. A
  cookie set by the API would be a *third-party cookie* for the website, and many
  browsers (e.g. Safari) block those, so login would randomly not work. A header
  works on any domain and is not affected by CSRF, because browsers never add it
  to requests by themselves.
- **Trade-off:** JavaScript can read `localStorage`, so if an attacker ever got
  their own script onto the page (XSS), they could steal the token. React escapes
  everything it renders and the token expires after 7 days, which limits this.
- **Improvement:** serve the API under the same domain as the website (for example
  a Vercel rewrite from `/api/*` to the Render URL). Then the API can set an
  `httpOnly`, `Secure`, `SameSite=Lax` cookie, which JavaScript cannot read at all.

### Rate limiting on login
Nothing stops someone from trying many passwords quickly (bcrypt makes each try
slow, but not impossible). Improvement: limit failed logins, e.g. at most 5 per
minute per IP address and per email, and answer `429 Too Many Requests` after that.

## Payments (Stripe test mode)

Checkout uses Stripe Checkout in **test mode** (no real money). Without Stripe keys
the site still works; only checkout answers "Payments are not configured".

**How a purchase works**
1. `POST /api/checkout` (logged in) re-reads prices and stock from the database,
   reserves the keys for 30 minutes (`FOR UPDATE SKIP LOCKED`, so two buyers never
   get the same key), creates a `pending` order and a Stripe Checkout Session.
2. The buyer pays on Stripe's page (test card `4242 4242 4242 4242`).
3. Stripe calls `POST /api/stripe/webhook` (signature-checked). Only this marks the
   order `paid` and the keys `sold`; then the keys appear on the success page and in
   My orders.
4. Abandoned payments: going back from Stripe cancels at once; otherwise Stripe's
   `checkout.session.expired` webhook (or a cleanup that runs every minute) puts the
   keys back on sale.

**Environment variables (backend)**

| Variable | Local `.env` | Render |
|---|---|---|
| `STRIPE_SECRET_KEY` | `sk_test_...` (Dashboard → Developers → API keys) | same |
| `STRIPE_WEBHOOK_SECRET` | `whsec_...` printed by `stripe listen` | `whsec_...` of the dashboard webhook endpoint |
| `FRONTEND_URL` | `http://localhost:5173` | your Vercel URL, e.g. `https://my-app.vercel.app` |

Checkout is only enabled when `STRIPE_SECRET_KEY` **and** `FRONTEND_URL` are set
(there is no default for `FRONTEND_URL`, so buyers are never sent to a wrong site).
The startup log says either why checkout is disabled or where Stripe sends buyers back.

**Webhook on Render:** Dashboard → Developers → Webhooks → Add endpoint →
`https://<your-api>.onrender.com/api/stripe/webhook`, events
`checkout.session.completed` and `checkout.session.expired`.

**Webhooks locally** (Stripe can't reach localhost, the Stripe CLI forwards them):

```bash
stripe login
```

```bash
stripe listen --events checkout.session.completed,checkout.session.expired,checkout.session.async_payment_succeeded,checkout.session.async_payment_failed --forward-to localhost:8080/api/stripe/webhook
```

Newer CLI versions require `--events` (the four events the webhook handles). It
prints a `whsec_...` secret: put it in `backend/.env` as `STRIPE_WEBHOOK_SECRET`.
