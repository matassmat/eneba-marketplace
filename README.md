# eneba-marketplace

An online marketplace for game keys, DLC and gift cards in the style of
[eneba.com](https://www.eneba.com), built as an internship homework task.
Many sellers offer the same product; buyers compare offers, pay with Stripe
(test mode), and get their digital key right after the payment is confirmed.

- **Live site:** `<YOUR VERCEL URL>` <!-- TODO: fill in -->
- **API:** `<YOUR RENDER URL>/api/products` <!-- TODO: fill in -->
- **Demo login:** `alice@example.com` / `password123` (or register your own account)
- **Test card:** `4242 4242 4242 4242`, any future date, any CVC

> The API runs on Render's free tier and sleeps when unused: the first request
> can take 30–60 seconds.

The full conversation with the AI assistant used during development is in
[`AI_LOG.md`](AI_LOG.md).

## Features

| Part | What it does |
|---|---|
| **Store** | All products with filters (platform, region, type, price), sorting (price, newest, best selling, biggest discount) and pagination. Filters live in the URL, so a filtered page can be shared, refreshed and navigated with Back. |
| **Homepage** | Hero banners, "Best sellers" and "Deals". Each block loads its **own endpoint** and has its own loading and error state, so one failing block doesn't break the page. |
| **Search** | From the header on every page. Looks at name, aliases ("GTA 5", "RDR2", "PSN"), platform and region. Typo-tolerant (PostgreSQL `pg_trgm`), e.g. "witchr" finds The Witcher 3 and "hogwrts" finds Hogwarts Legacy. |
| **Product page** | Details, a featured (cheapest) offer and all sellers' offers with rating and stock; sold-out offers greyed out; wishlist heart. |
| **Checkout** | Cart → Stripe Checkout (test mode) → keys. Keys are reserved during payment and released if it's abandoned. Only Stripe's signed webhook marks an order paid. |
| **Accounts** | Register / log in (bcrypt + JWT, 7 days). Order history, wishlist and checkout need login; you're sent back to where you were after logging in. |
| **Eneba styling** | Colors, Metropolis font, spacing and components follow eneba.com; responsive down to phone width. |

## Architecture

```mermaid
flowchart LR
    B[Browser<br/>React + Vite + TS<br/>on Vercel] -- "REST/JSON<br/>Authorization: Bearer JWT" --> A[Go API<br/>net/http + pgx<br/>on Render]
    A -- SQL --> D[(PostgreSQL<br/>Neon)]
    A -- "create / expire<br/>Checkout Session" --> S[Stripe]
    B -- "pays on Stripe's page" --> S
    S -- "signed webhook<br/>checkout.session.completed / expired" --> A
```

**Tech stack**
- **Backend:** Go (standard library `net/http`), `pgx` for PostgreSQL,
  `golang.org/x/crypto/bcrypt`, `golang-jwt/jwt`, official `stripe-go`.
- **Database:** PostgreSQL on Neon, with `pg_trgm` for typo-tolerant search over a
  generated `search_text` column (name + aliases + platform + region).
- **Frontend:** React 19 + TypeScript + Vite, React Router, CSS Modules with
  design tokens (CSS variables) in one global file. No UI library.

**Project structure**

```
backend/
  main.go                    routes, config, server start/shutdown
  cmd/migrate                runs migrations/*.sql once each (schema_migrations table)
  cmd/seed                   loads demo data (wipes everything first!)
  cmd/checkimages            checks that every product/banner image URL works
  migrations/                numbered schema changes (never edited after being applied)
  seed/seed.sql              demo products, sellers, offers, keys, users, orders
  internal/config            environment variables / .env
  internal/auth              bcrypt passwords, JWT tokens
  internal/middleware        CORS, auth (RequireAuth/OptionalAuth), NUL-byte guard
  internal/payments          Gateway interface + Stripe implementation
  internal/handlers          HTTP handlers + SQL (products, home, auth, wishlist,
                             orders, checkout, reservations) and tests
frontend/src/
  api/                       fetch wrapper, TypeScript types, useApi hook
  auth/  cart/               login state and cart (React Context + localStorage)
  components/                Header, Footer, ProductCard, OrderCard, ...
  pages/                     one folder per page
  styles/global.css          design tokens (colors, fonts, spacing)
```

## Key decisions

- **Prices are integer cents** everywhere (no floating-point rounding errors).
  The backend **never trusts prices or stock from the browser**.
- **"From price"** = cheapest offer that still has stock; **stock** = number of
  available keys of an offer.
- **Key reservation:** checkout locks keys with `SELECT … FOR UPDATE SKIP LOCKED`
  in one transaction, so two buyers can never get the same key (tested).
- **Payment confirmation only by webhook:** the success page waits for the
  backend, which only marks an order paid when Stripe's signed webhook arrives.
  Webhook handling is idempotent (Stripe may send an event twice).
- **Reservations last 30 minutes** (Stripe's minimum session lifetime), plus a
  cleanup safety net in case the "expired" webhook never arrives. Starting a new
  checkout closes the user's own older unpaid one.
- **Homepage blocks** each have their own endpoint and loading/error state.
- **Token in localStorage** because frontend and API are on different domains
  (see "Known issues / next steps").
- **Migrations are append-only:** applied files are never edited; changes go into
  a new numbered file.

## Running locally

**Requirements:** Go 1.25+, Node.js 20.19+ (or 22), a PostgreSQL database
(e.g. a free Neon project; enable the `pg_trgm` extension).

**1. Backend**

```bash
cd backend
```

Copy `.env.example` to `.env` and fill in `DATABASE_URL` and `JWT_SECRET`
(generate one with `openssl rand -hex 32`). Then:

```bash
go run ./cmd/migrate
```

```bash
go run ./cmd/seed
```

```bash
go run .
```

The API runs on http://localhost:8080 (try `/api/products`).

**2. Frontend** (in a second terminal)

```bash
cd frontend
```

```bash
npm install
```

```bash
npm run dev
```

Open http://localhost:5173. The frontend calls `http://localhost:8080` unless
`VITE_API_URL` is set (see `frontend/.env.example`).

**3. Payments (optional)** — see "Payments (Stripe test mode)" below.

### Environment variables

| Backend | Required | Meaning |
|---|---|---|
| `DATABASE_URL` | yes | PostgreSQL connection string |
| `JWT_SECRET` | yes | at least 32 random characters; signs login tokens |
| `PORT` | no (8080) | HTTP port (Render sets it) |
| `CORS_ORIGIN` | no (`http://localhost:5173`) | the frontend's origin allowed to call the API (one origin) |
| `STRIPE_SECRET_KEY` | for checkout | `sk_test_…` |
| `STRIPE_WEBHOOK_SECRET` | for checkout | `whsec_…` |
| `FRONTEND_URL` | for checkout | where Stripe sends the buyer back |

| Frontend | Meaning |
|---|---|
| `VITE_API_URL` | the API's URL (no trailing slash needed), read at **build** time |

## Tests

**Backend** (Go):

```bash
cd backend
```

```bash
go test ./...
```

Without a test database only the unit tests run (passwords, tokens, search
escaping); the database tests are skipped. To run everything, point
`TEST_DATABASE_URL` at a **separate, throw-away** database (e.g. a Neon branch).
The tests wipe it and refuse to run if it equals `DATABASE_URL`:

```bash
TEST_DATABASE_URL="postgres://..." go test ./...
```

The database tests cover: search (aliases, typos, platform; no random matches),
database prices instead of browser prices, two buyers
racing for the last key, "not enough stock" reserves nothing, only a correctly
signed webhook marks an order paid (also when sent twice), keys hidden until
paid, cancel releases keys for resale, other users can't see or cancel your
order, a new checkout closes your old unpaid one, expired reservations go back
on sale, and bad product-list input returns 400.

**Frontend:** `npm run build` (type-check) and `npm run lint`. The UI was tested
by hand and with scripted browser runs (Playwright) during development; there are
no committed frontend tests yet.

## API

| Method & path | Login | Description |
|---|---|---|
| `GET /api/products` | – | list with `search`, `platform`, `region`, `type`, `min_price`, `max_price` (cents), `sort` (`price_asc`, `price_desc`, `newest`, `bestselling`, `discount`), `page`, `page_size` |
| `GET /api/products/{slug}` | optional | product + offers; `in_wishlist` when logged in |
| `GET /api/filters` | – | platforms, regions, types for the filters |
| `GET /api/home/banners` | – | active banners by position |
| `GET /api/home/bestsellers` | – | top 10 by sold keys |
| `GET /api/home/deals` | – | top 10 in-stock products by discount |
| `POST /api/auth/register`, `POST /api/auth/login` | – | `{email, password}` → `{token, user}` |
| `GET /api/auth/me` | yes | current user |
| `GET /api/wishlist`, `PUT`/`DELETE /api/wishlist/{productId}` | yes | wishlist |
| `GET /api/orders`, `GET /api/orders/by-session/{id}` | yes | my orders (keys only for paid orders) |
| `POST /api/checkout` | yes | `{items: [{offer_id, quantity}]}` → Stripe URL; 409 with `problems` if stock is short |
| `POST /api/checkout/cancel` | yes | `{session_id}` → closes an unpaid checkout |
| `POST /api/stripe/webhook` | Stripe signature | payment confirmed / expired |

## Deployment

- **Backend on Render:** root directory `backend`, build `go build -o app .`,
  start `./app`, environment variables as in the table above.
- **Frontend on Vercel:** root directory `frontend`, preset Vite, output `dist`,
  `VITE_API_URL` = the Render URL. `frontend/vercel.json` sends every path to
  `index.html`, so refreshing e.g. `/store` works.
- **Database:** after pulling new code, run `go run ./cmd/migrate` against Neon.

## Payments (Stripe test mode)

Checkout uses Stripe Checkout in **test mode** (no real money). Without Stripe keys
the site still works; only checkout answers "Payments are not configured".

**How a purchase works**
1. `POST /api/checkout` (logged in) re-reads prices and stock from the database,
   closes the user's own older unpaid checkout, reserves the keys for 30 minutes
   (`FOR UPDATE SKIP LOCKED`, so two buyers never get the same key), creates a
   `pending` order and a Stripe Checkout Session.
2. The buyer pays on Stripe's page (test card `4242 4242 4242 4242`).
3. Stripe calls `POST /api/stripe/webhook` (signature-checked). Only this marks the
   order `paid` and the keys `sold`; then the keys appear on the success page and in
   My orders.
4. Abandoned payments: going back from Stripe cancels at once; otherwise Stripe's
   `checkout.session.expired` webhook (or a cleanup that runs every 5 minutes) puts
   the keys back on sale.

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

## Known issues / next steps

**Known issues**
- **Cold start:** Render's free tier sleeps; the first request after a break takes 30–60 s.
- **Login token in `localStorage`:** frontend and API are on different domains, so an
  API cookie would be a third-party cookie (blocked by many browsers). The trade-off:
  injected JavaScript could read the token. React escapes all output and tokens expire
  after 7 days. *Next step:* serve the API under the website's domain (e.g. a Vercel
  rewrite of `/api/*`) and switch to an `httpOnly`, `Secure`, `SameSite=Lax` cookie.
- **No login rate limiting:** bcrypt makes guessing slow, not impossible. *Next step:*
  at most ~5 failed logins per minute per IP and per email, then `429 Too Many Requests`.
- **Payment for an already-cancelled order** (very unlikely with the 30 + 5 minute
  timing) is only logged as `REFUND NEEDED`; there is no automatic refund.
- **Re-seeding the database** restarts user ids, so an old login token can point to a
  different new user. Only relevant in development: log out (or change `JWT_SECRET`)
  after re-seeding.
- **Search and swapped letters:** trigram matching handles missing or wrong letters
  ("witchr", "hogwrts") but not two swapped letters ("wicther"); lowering the threshold
  enough for that would also match unrelated words (measured: "fifa" → "GTA Five").
  *Next step:* add an edit-distance check per word (PostgreSQL `fuzzystrmatch`).
- **Filters** accept one value per group (e.g. one platform at a time) and show no counts.
- **Two products with the same name** (e.g. Elden Ring GLOBAL and EUROPE) look alike on
  cards; the region tag is the only difference.
- **"Recommended" sort** is alphabetical.
- **Phone layout of the product page:** the buy button is far below the title.
- **No frontend tests committed** (the UI was tested with scripted browser runs).
- `migrations/001_schema.sql` still says keys are assigned by the webhook; keys are
  actually linked at reservation and only *shown* after payment. The file isn't edited
  because applied migrations are never changed.

**Next steps**
- "Added to cart" confirmation, a copy button for keys, a "waking up the server" message.
- Automatic refund for payments on cancelled orders; emailing keys after payment.
- Admin tools to add products, offers and keys (today only through `seed.sql`).
- Encrypt key codes at rest; a real shop would not store them as plain text.
