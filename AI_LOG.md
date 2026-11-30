# AI Log

Conversation log with the AI assistant (Claude Code), appended at the end of every session.

---

## Session 1 — 2026-11-30: Backend setup, schema, seed, product endpoints

### Prompt (me)

> I'm building an Eneba-style marketplace for an internship homework assignment. I must be able to explain all the code, so work step by step, keep it simple, and after each step explain what each file does and why. Dont add libraries or features I didn't ask for. At the end of every session, append our conversation to AI_LOG.md in the repo root, because I will need to show it to the interviewers.
>
> STACK: Backend in Go with standard libraries and pgx for Postgres. Database: Neon Postgres (connection string in backend/.env). Frontend later: React + Vite + TypeScript. Auth later: bcrypt + JWT written in Go. If you have improvement ideas share them but don't implement on your own choice.
>
> DATA MODEL (prices are int cents): users, products, sellers, offers, wishlists (PK user_id+product_id), keys, orders (with stripe_session_id), order_items, banners.
>
> DECISIONS: price lives in offers, "from price" = MIN(offers.price_cents); stock = count of available keys per offer; cart is frontend-only (localStorage) sent to /api/checkout; Stripe Checkout in sandbox, keys assigned in the webhook.
>
> For now:
> 1. Set up /backend: go.mod, main.go, clear folder structure, DATABASE_URL from .env, .gitignore, .env.example
> 2. SQL migration creating all tables with foreign keys and indexes + trigram index on products.name
> 3. Seed: 15–20 real games (Steam header images), 4 sellers, 2–3 offers per product, 5 fake keys per offer, 3 banners, fake users, random wishlists
> 4. GET /api/products (search, platform, region, type, min_price, max_price; sort price_asc/price_desc/newest) and GET /api/products/{slug} (product + offers with seller name, rating, stock), both with wishlist_count
> 5. CORS for the frontend on localhost
>
> Stop after this step and explain everything. Tell me how to run it and test with curl. Ask questions rather than proceeding.

### What the AI did

Created `backend/`:

| File | Purpose |
|---|---|
| `go.mod` / `go.sum` | Go module; only dependency is `pgx/v5` |
| `main.go` | Entry point: load config → connect DB → register routes on `http.ServeMux` → wrap in CORS → listen |
| `internal/config/config.go` | Reads `DATABASE_URL`, `PORT` (8080), `CORS_ORIGIN` (http://localhost:5173); includes a ~20-line `.env` parser so no extra library is needed |
| `internal/db/db.go` | Creates a `pgxpool` connection pool and pings it |
| `internal/middleware/cors.go` | Sets CORS headers, answers OPTIONS preflight with 204 |
| `internal/handlers/json.go` | `writeJSON` / `writeError` helpers (errors are always `{"error": "..."}`) |
| `internal/handlers/products.go` | `List` and `Get` handlers with the SQL |
| `cmd/migrate/main.go` | Runs `migrations/*.sql` in name order |
| `migrations/001_schema.sql` | All tables, FKs, CHECK constraints, indexes, trigram GIN index |
| `migrations/002_seed.sql` | 20 products (19 games + 1 DLC), 4 sellers, 54 offers, 270 keys, 5 users, random wishlists, 3 banners |
| `.gitignore`, `.env.example` | Ignore `.env` and the built binary; template for the env file |

Key choices explained:
- Go 1.22+ `ServeMux` patterns (`GET /api/products/{slug}`) → no router library.
- Dynamic WHERE built with `$1, $2…` placeholders → no SQL injection; sort uses a whitelist map.
- Search = `ILIKE '%term%'` OR pg_trgm word-similarity `term <% name` (typo tolerant: "witchr" finds The Witcher 3). Without `sort`, search results are ordered by similarity.
- `min_price` / `max_price` are in cents and filter on the "from price".
- `order_items.key_id` is nullable because the key is assigned later in the Stripe webhook.
- Seed is re-runnable (starts with `TRUNCATE … RESTART IDENTITY`) — dev only. All demo users' password: `password123`.
- Same game in another region = separate product (e.g. Elden Ring GLOBAL and EUROPE), like on Eneba.

Tested locally against Postgres 16: migrations (run twice), every filter, sorts, typo search, 400 on bad params, 404 on unknown slug, CORS preflight.

Improvement ideas suggested (NOT implemented, waiting for decision):
- `UNIQUE (order_items.key_id)` so one key can never be sold twice; `UNIQUE (orders.stripe_session_id)` so a webhook retry can't double-process.
- `UNIQUE (keys.code)`; `keys.reserved_at` so reserved keys of abandoned checkouts can be released.
- "From price" only over offers that have stock.
- Pagination (`limit`/`offset`) on `/api/products`; `GET /api/banners` endpoint.
- `UNIQUE (offers.product_id, offers.seller_id)`.
- Encrypt key codes at rest.

Questions asked: see the end of the session reply (cents vs euros in query params, gift cards in seed, image check).
