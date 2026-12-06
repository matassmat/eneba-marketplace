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

Questions asked: cents vs euros in query params, gift cards in seed, image check.

### Follow-up prompt (me)

> I started the server. Curl works. Answers: 1. No, cents stay in the API, frontend converts to euros. 2. Yes, add a few gift cards with another image source. 3. I will check the images locally.
>
> Implement UNIQUE(order_items.key_id), (orders.stripe_session_id), (offers.product_id, seller_id), (keys.code). Implement keys.reserved_at. From price only from offers that have stock. Pagination on GET /api/products. Return total count too so the frontend can show page numbers. Leave the banner endpoint for the homepage step.

### What the AI did

- **New migration `migrations/002_constraints_reserved_at.sql`** (instead of editing 001, because 001 was already applied on Neon and `CREATE TABLE IF NOT EXISTS` would not change existing tables):
  - `CREATE UNIQUE INDEX IF NOT EXISTS` on `order_items(key_id)`, `orders(stripe_session_id)`, `offers(product_id, seller_id)`, `keys(code)`. A unique index behaves like a UNIQUE constraint but supports `IF NOT EXISTS`, so the file is re-runnable. NULLs are not equal to each other, so many order items can still have `key_id = NULL` before the webhook.
  - Dropped `offers_product_id_idx`: the new `(product_id, seller_id)` index starts with `product_id` and covers it.
  - `ALTER TABLE keys ADD COLUMN IF NOT EXISTS reserved_at TIMESTAMPTZ` (used later in checkout to release abandoned reservations).
- **Seed renamed `002_seed.sql` → `999_seed.sql`** so it always runs after all schema migrations.
- **Seed additions:** 4 gift cards (Steam 20/50 EUR, Xbox 25 EUR, PlayStation 20 EUR) with placehold.co images (460x215, same size as Steam headers); gift card offers priced at 95–102% of face value; the cheapest Elden Ring GLOBAL offer is set to sold out to demonstrate the stock rule.
- **From price / offer_count now only count offers with at least one `available` key** (shared `inStock` SQL snippet used by list and detail). Detail still returns sold-out offers (`stock: 0`), listed after the in-stock ones.
- **Pagination:** `page` (default 1) and `page_size` (default 20, max 100). Response changed from an array to `{"items": [...], "total": N, "page": 1, "page_size": 20}`. Total comes from a separate `SELECT COUNT(*)` that shares the same FROM + WHERE string as the page query, so it always matches the filters. Every ORDER BY ends with `p.id` so pages are stable.
- Bug found while testing and fixed: `ORDER BY stock = 0` failed (Postgres can't use an output alias inside an expression) → stock moved into a `LEFT JOIN LATERAL`.
- `writeJSON` now uses `SetEscapeHTML(false)` so `>` is not sent as `\u003e`.

Tested locally by first applying the OLD migrations (like Neon is now), then running the new migrate twice: constraints created, duplicate inserts rejected, pagination/total/filters/sorts correct, sold-out offer excluded from the from price, 400 on bad page/page_size.

### Follow-up prompt (me)

> Works on Neon. Three things:
> 1. Every migrate now runs the 999 seed which truncates everything. Track applied migrations in a schema_migrations table so each migration only runs once, move the seed out of migrations into a separate command that I run manually, and explain how schema_migrations works.
> 2. I don't want to check images manually. Add a small tool like cmd/checkimages that sends a HEAD request to every product and banner image URL and prints OK or BROKEN. Later in the frontend, every image should have an onError fallback to an Eneba-style placeholder (purple gradient with the product name), so a broken URL never shows as a broken image.
> 3. Explain simply, as if to someone new to SQL: what LEFT JOIN LATERAL does in the product list query and why it's needed; how search works: ILIKE vs the <% word similarity operator.

### What the AI did

- **`cmd/migrate/main.go` rewritten:** creates `schema_migrations (version TEXT PRIMARY KEY, applied_at)`. For each `migrations/*.sql` file in name order: skip if its file name is already in the table; otherwise run the file AND insert its name **in one transaction** (both happen or neither). Prints how many new migrations were applied.
  - On the existing Neon DB the first run re-runs 001 and 002 once (they are idempotent, `IF NOT EXISTS`) and records them; after that they never run again.
  - Rule from now on: never edit an applied migration; add a new numbered file.
- **Seed moved:** `migrations/999_seed.sql` → `seed/seed.sql`, run manually with the new `cmd/seed/main.go` (also in one transaction, so a failed seed doesn't leave an empty DB after the TRUNCATE).
- **New `cmd/checkimages/main.go`:** reads all product + banner image URLs (`UNION ALL`), sends a HEAD request to each (10 s timeout), prints `OK` or `BROKEN (reason) url`; BROKEN = network error, non-2xx status, or a Content-Type that isn't `image/*`. Exits with code 1 if anything is broken.
- **Noted for the frontend step (not implemented yet):** every `<img>` gets an `onError` fallback to an Eneba-style placeholder (purple gradient + product name).
- Tested locally: simulated the current Neon state, migrate ×2 (second run applies 0, users kept), seed, a deliberately broken migration (rolled back and not recorded), checkimages against a local server (OK / 404 / HTML-not-image all detected). Steam CDN is blocked in the AI's sandbox, so real image checks must be run locally.
- Explained LEFT JOIN LATERAL and ILIKE vs `<%` in plain language (see the session reply).

### Follow-up prompt (me)

> Why does it give me this error?
> `go run ./cmd/checkimages` → `stat C:\Users\matas\dev\eneba-marketplace\backend\cmd\checkimages: directory not found`

### AI answer

The folder exists only in the latest pushed commit (`d0bc297`, verified on `origin/claude/eneba-marketplace-setup-308isq`); the local copy hadn't pulled it yet. Fix: `git status` → (if needed `git fetch origin` + `git checkout claude/eneba-marketplace-setup-308isq`) → `git pull`, then from `backend`: `go run ./cmd/migrate` (creates `schema_migrations`, records 001/002) and `go run ./cmd/checkimages`. Note: `migrations/999_seed.sql` moved to `seed/seed.sql`.

---

## Session 2 — 2026-11-30: Frontend (React + Vite + TypeScript)

### Prompt (me)

> (Shared the assignment's technical requirements: React (TypeScript preferred), backend in PHP or Go, REST or GraphQL, any database, "a few features done extensively beat many fitting minimal requirements".)
>
> Since this is a private test project, from now on commit and push directly to main.
> checkimages result: 26 OK, 1 BROKEN — banner "Cyberpunk 2077: Phantom Liberty" (404) library_hero.jpg. Fix it in seed.sql.
>
> Set up /frontend with React + Vite + TypeScript. Keep it simple: React Router for pages, CSS modules + one global CSS file with Eneba design tokens (colors, fonts, spacing as CSS variables). Explain the folder structure and each file.
> 1. Header on every page: logo text, search bar, cart icon with count, login link. Search submits to the store page.
> 2. Store page (/store): product grid, filters on the left (platform, region, type, price range), sort dropdown, search, pagination. Filters live in the URL query string.
> 3. Product page: image, details, wishlist count, offers (seller, rating, price, stock, "Add to cart"), sold-out offers grayed out.
> 4. Cart in localStorage (add/remove, /cart page with total). No checkout yet.
> Styling: match eneba.com (dark purple background, yellow buttons, image-on-top cards, bold prices). Open it in my browser if needed, or ask for screenshots.
> Stop after this and tell me how to run frontend + backend together.

### What the AI did

- **Git:** `main` on GitHub already contained the work (merged by me); merged the remaining AI_LOG commit into `main` (one AI_LOG conflict resolved by keeping both entries). Working on `main` from now on.
- **Seed fix:** Phantom Liberty has no `library_hero` on Steam → banner now uses the base Cyberpunk 2077 hero image (app 1091500). Needs `go run ./cmd/seed` + `go run ./cmd/checkimages` locally to confirm.
- **eneba.com access:** the Chrome browser tools weren't connected in this cloud session and eneba.com is blocked from the sandbox, so the styling is based on the AI's knowledge of Eneba's design + my description. All colors are tokens in `global.css`, so screenshots can be used later to fine-tune.
- **Scaffold:** `create-vite` (react-ts template), removed demo files. Only added library: `react-router` (v8).
- **Structure:**
  - `src/main.tsx` — mounts React; wraps the app in `BrowserRouter` + `CartProvider`; imports `global.css` first.
  - `src/App.tsx` — header + routes: `/` → `/store`, `/store`, `/product/:slug`, `/cart`, `/login` (placeholder), `*` (404).
  - `src/styles/global.css` — design tokens (colors, font, font sizes, 4px spacing scale, radius, shadow) + reset + shared `.container`, `.btn-primary` (yellow), `.btn-secondary`.
  - `src/api/types.ts` — TS interfaces mirroring the Go JSON; `src/api/client.ts` — `fetchProducts`, `fetchProduct`, error handling, `VITE_API_URL`.
  - `src/utils/format.ts` — cents → "€19.99", discount %, type labels.
  - `src/cart/CartContext.tsx` — cart state in React Context, saved to localStorage; items are offers; quantity capped by stock.
  - `components/` — `Header`, `ProductImage` (onError → purple gradient placeholder with the name), `ProductCard`, `Pagination`.
  - `pages/` — `StorePage` (+ `Filters`), `ProductPage`, `CartPage`, `MessagePage`.
- **Store:** URL query string is the single source of truth and uses the same param names as the API, so it's passed straight through. Filter changes reset to page 1. Price inputs are euros, URL/API stay in cents. Old results stay visible (faded) while new ones load; stale requests are aborted with `AbortController`.
- **Lint:** oxlint warned about `setState` inside `useEffect` (5×). Refactored: forms re-mount with a `key` instead of syncing state in effects; data fetching stores `{query, data/error}` and derives `loading`. Lint now clean.
- **Tested end-to-end** (local Postgres + Go API + Vite + headless Chromium): redirect, 24 results/20 per page, filters → URL, reload keeps filters, Clear all, pagination, typo search from header, sold-out offer grayed + disabled, add to cart + header badge, cart quantity/remove, localStorage survives reload, 404s, no JS errors, no horizontal scroll on a phone. Image fallback verified (Steam CDN blocked in the sandbox → all placeholders).
- **Bugs found via screenshots and fixed:** (1) page titles stuck to the header because `global.css` was imported after the component CSS and its `.container` padding overrode the pages' padding-top → import `global.css` first; (2) on phones the filter panel filled the whole first screen → collapsible "Show/Hide" on small screens.

### Follow-up prompt (me): Eneba styling pass

> Shared 5 screenshots of eneba.com (header, hero, product cards, eGift cards, product page) plus the assignment's feature list, and a detailed design reference written by another agent from those screenshots: colors (`#4618AC` page, `#1F0A4D` cards, `#5825CC` offer panel, `#FAD318` yellow with black text, `#84E916` discount, `#23C299` region), Metropolis font (400/600/800), square corners, no shadows, 1200px container, 20px gaps, exact font sizes/weights, two-row header, 5:7 portrait product cards, 3-column product page with an offer panel, footer.
>
> Rules: update design tokens; markup changes only in Header, ProductCard, ProductPage layout and Filters, only for styling; no new libraries; original "eneba" wordmark (not their logo); Steam portrait covers in seed.sql, portrait placeholders for gift cards. Skip cashback, countdown, popups, express pay, ratings, and anything else outside the PDF scope. Show a short plan first and wait for OK.

### AI plan → my answers

The AI proposed an 8-point plan (tokens + self-hosted font, header, card, product page, filters, CSS-only elsewhere, seed images, verification) and asked two questions.
Me: plan OK; copy the three font files; Register → /login until auth is OK; **a simple static Footer in App.tsx is allowed**; skip the wishlist heart in the header for now.

### What the AI did

- **Font:** copied `metropolis-400/600/800.woff2` (+ LICENSE, public-domain Unlicense) from the `@fontsource/metropolis` npm tarball into `frontend/public/fonts/` — not installed as a dependency. `@font-face` with `font-display: swap`; fallback Arial/Helvetica.
- **`global.css` rewritten:** all reference colors as tokens, named font sizes (10/12/14/15/16/19/22/26/30/32), weights 400/600/700/800, 20px layout gap, radius tokens only for the pill (5px) and tags (2px), 1200px container, 35px button height. Square yellow `.btn-primary` (black 15/800 text) and white-outline `.btn-secondary`. `#root` is a flex column so the footer stays at the bottom.
- **Header:** two rows. Row 1: original logo (CSS conic-gradient blob + extra-bold "eneba" text), transparent search with 1px white border and the magnifier on the left (19px/800 placeholder), outline cart icon with badge, "Log in | Register" (both → /login). Row 2: darker strip with links into existing store filters (Store, Games, DLC, Gift Cards, Steam, Xbox, PlayStation) and a gradient "Best deals" pill (→ sort by price). Header is no longer sticky (Eneba's isn't).
- **ProductCard:** 5:7 portrait cover, dark platform strip at the bottom of the image, name 12/800 (2 lines), green uppercase region, "From ~~old~~ -X%" row, 22/800 price. Wishlist count removed from cards (still on product page).
- **ProductPage layout:** breadcrumbs; 3 columns — cover | title + ribbon-shaped wishlist counter + feature rows (region, platform "Activate/redeem on…", "Digital key · Instant delivery") + publisher/date/genres | `#5825CC` panel with "FEATURED OFFER" (cheapest in-stock offer), 32/800 price, "Sold by", yellow Add to cart, yellow "+N offers from €X" jump link to the full offers list. The add-to-cart code was moved into a small `AddToCartButton` so the panel and the offer rows share it (same behavior as before).
- **Filters:** CSS only (dark square panel, uppercase labels, yellow radios, square inputs); logic unchanged.
- **CSS-only:** ProductImage 5:7 + placeholder, Pagination (yellow active page), Cart page (portrait thumbnails, summary uses the offer-panel purple), Message page.
- **Footer (new, static):** Shop / Platforms / Account link columns to existing routes + a "not affiliated with Eneba" note.
- **Seed:** game images → `library_600x900.jpg` (Steam portrait, 2:3, cropped to 5:7 by `object-fit: cover`); gift cards → placehold.co 600×840. Needs `go run ./cmd/seed` + `go run ./cmd/checkimages` locally.
- **Verified:** build + lint clean; same end-to-end browser test as before (filters/URL, reload, pagination, typo search, sold-out offer, cart/localStorage, 404s, phone width) plus featured panel content, Metropolis 800 actually loaded, body color `#4618AC`, footer present. Fixed one issue seen in screenshots: footer divider was wider than the columns.

### Follow-up prompt (me)

> `BROKEN product Cyberpunk 2077: Phantom Liberty (404 Not Found) https://cdn.akamai.steamstatic.com/steam/apps/2138330/library_600x900.jpg` — one picture is still broken.

### What the AI did

Steam doesn't generate the portrait `library_600x900` cover for DLCs (only for full games). Phantom Liberty now uses the base Cyberpunk 2077 cover (app 1091500), a URL that already passed `checkimages`, with a comment in `seed.sql` explaining why. Same fix as the earlier Phantom Liberty banner. Re-run `go run ./cmd/seed` and `go run ./cmd/checkimages`.

### Follow-up (me)

> `checkimages`: 27 OK, 0 BROKEN.

All product and banner images verified on my machine.

---

## Session 3 — 2026-12-01: Deployment check (Render + Vercel)

### Prompt (me)

> I'm setting up Render for the backend and Vercel for the website. Check the settings:
> Render: branch main, root directory `backend/`, env vars: database url and cors origin.
> Vercel: root directory `frontend`, preset Vite, output `dist`, env `VITE_API_URL` = my Render URL.

### What the AI did

- Checked the code against the settings: the server reads `PORT` (Render sets it) and listens on all interfaces; a missing `.env` is fine; env names must be exactly `DATABASE_URL` and `CORS_ORIGIN`.
- **Added `frontend/vercel.json`** with a rewrite of every path to `/index.html`. Without it, refreshing `/store`, `/product/...` or `/cart` on Vercel (or opening a shared filtered link) returns Vercel's 404, because React Router handles those URLs in the browser and there is no real file at that path.
- Pointed out the value rules: `CORS_ORIGIN` = the exact Vercel URL (https, no trailing slash, only one origin, so Vercel preview URLs will be blocked); `VITE_API_URL` = the Render URL with https and no trailing slash; `VITE_` vars are baked in at build time, so redeploy Vercel after changing it. Render build/start commands: `go build -o app .` / `./app`. Free Render instances sleep (first request ~30–60 s).

---

## Session 4 — 2026-12-02: Homepage (+ my own GET /api/filters)

### Prompt (me)

> Homepage. The PDF says each block gets its content from its own backend endpoint and nothing is hardcoded in the frontend.
> Backend, one endpoint per block: active banners ordered by position; bestsellers (top 10 by sold keys); top 10 in-stock products with the biggest discount (reuse the product card JSON shape).
> Frontend: `/` becomes the homepage. Hero: one large banner + smaller ones on the side, like Eneba. Best sellers and Deals rows of product cards, each with a "See all" outline button to /store. Each block fetches its own endpoint with its own loading and error state, so the page doesn't break if one part breaks.
> Don't change store/product/cart logic, no new library. I'll write GET /api/filters myself. Show a short plan first, and give improvement ideas.

### AI plan → my answers

Plan: `home.go` with 3 endpoints reusing the store query; seed sales data; fix banner links (`/products/...` → the real route `/product/...`); portrait tiles; `useApi` hook; HeroBanners + ProductRow; isolation test. Questions + ideas.
Me: seed option B (fake paid orders + order_items for the sold keys); yes to a 4th active + 1 inactive banner; use `/api/home/banners|bestsellers|deals`; yes to `sort=bestselling`, `sort=discount` and Cache-Control; skip the sections endpoint and 30-day sales.

### Side quest: my GET /api/filters

I asked how the query should look. AI suggested one row with three subqueries: `COALESCE((SELECT array_agg(DISTINCT platform ORDER BY platform) FROM products), '{}')` (and the same for region/type), explained DISTINCT / array_agg / ORDER BY inside the aggregate / why COALESCE (so an empty table gives `[]`, not `null`), and why not `SELECT DISTINCT platform, region, type` (that gives combinations). I wrote the handler; the AI compiled it in a throw-away copy and ran it against a seeded DB (`{"platforms":["GOG","PSN","Steam","Xbox Live"],...}`, empty table → `[]`) and suggested doc comments, the `main.go` lines and an optional Cache-Control. My push hadn't reached GitHub (rejected because `main` had a newer commit) → fix: `git pull` then `git push`. The AI placed its `main.go` lines where it expected a conflict-free merge (a simulation gave 0 conflicts), but my real commit put the route lines in a different spot, so `main.go` did conflict. The AI resolved it by keeping both (my `/api/filters` routes, then the `/api/home/*` routes), built it, and smoke-tested all endpoints (filters, 3 home blocks, sort=bestselling, product detail: all 200).

### What the AI did

- **`products.go`:** two shared SQL expressions, `soldCount` (sold keys per product) and `discount` (`(original − from) / original`, float, NULL-safe), and two new whitelisted sorts `bestselling` and `discount`.
- **New `handlers/home.go`:** `GET /api/home/banners` (active, by position), `GET /api/home/bestsellers` (sold > 0, by sold count), `GET /api/home/deals` (in stock and from price < original, by discount), LIMIT 10. Bestsellers/deals reuse `productColumns + productFrom + scanSummary`, so the JSON and the from-price/stock rules are identical to the store. `Cache-Control: public, max-age=60` on successful responses only.
- **Seed:** every offer sells 0–3 of its 5 keys (window function `row_number() OVER (PARTITION BY offer_id)`); one **paid order + order_item per sold key** (linked via a fake unique `stripe_session_id = 'cs_test_seed_<key id>'`), so every sold key belongs to an order (checked: 99 sold keys, 99 orders, 99 items, 0 orphans). Banners: links fixed to `/product/<slug>`, banner 1 wide image, banners 2–4 portrait covers, banner 5 inactive.
- **Frontend:** `api/useApi.ts` (per-block data/error/loading/retry, AbortController, derived loading); `pages/HomePage/` = `HomePage`, `HeroBanners` (first banner large with title/subtitle/"Shop now", others as tall tiles; phone: tiles swipe sideways), `ProductRow` (5 visible cards, horizontal scroll, "See all" → `/store?sort=bestselling` / `/store?sort=discount`), `BlockError` (message + Try again); pulsing `.skeleton` placeholders (still for reduced-motion users). `/` → HomePage, logo → `/`, store dropdown has the two new sorts.
- **Tested:** endpoints vs. a SQL cross-check; full browser test; **isolation:** deals forced to 500 → hero and best sellers still render, Deals shows the error, "Try again" recovers; banners network failure → rows still render; slow bestsellers → skeleton while deals are already shown; phone width; no JS errors. Fixed from screenshots: banner fallback showed the title twice (hidden the placeholder text inside banners), hero text aligned with the page content.

---

## Session 5 — 2026-12-02: Store filters from /api/filters, then auth plan

### Prompt (me)

> Homepage works. Make the store filters use my /api/filters endpoint instead of the hard-coded lists. You do it.
> Then: accounts and wishlist (register/login with bcrypt + 7-day JWT, protected order history now and checkout later with redirect back after login, generic "Invalid email or password", header shows email + Log out, wishlist heart on the product page + "My wishlist" page, Eneba-style login/register pages). Show a plan first with the endpoints, and explain where the token is stored in the browser and why (frontend and backend are on different domains).

### What the AI did (filters)

- `types.ts`: `FilterOptions`; `client.ts`: `fetchFilters()`.
- `Filters.tsx`: removed the hard-coded `PLATFORMS` / `REGIONS` / `TYPES`; the options come from `useApi(fetchFilters)` with their own loading skeleton and error + "Try again". The price filter doesn't depend on the endpoint, so it always works. Filter logic (URL params, onChange) unchanged.
- Tested in the browser: options come from the API (GOG, PSN, Steam, Xbox Live / EUROPE, GLOBAL / DLC, Game, Gift card), filtering and deep links still work; with /api/filters forced to 500 the products and price filter still work and retry recovers; no JS errors.

### Auth plan → my answers

The AI proposed: endpoints `POST /api/auth/register`, `POST /api/auth/login`, `GET /api/auth/me`, `GET /api/wishlist`, `PUT|DELETE /api/wishlist/{productId}`, `GET /api/orders`; AuthContext + RequireAuth + login/register/wishlist/orders pages; token in `localStorage` + `Authorization: Bearer` header (explained: frontend and API are different sites, so an API cookie would be a third-party cookie that browsers block; a header works cross-domain and isn't affected by CSRF; downside = readable by injected JS).
Me: bcrypt via `golang.org/x/crypto/bcrypt` yes; **JWT via the `golang-jwt` library, not hand-written** (hand-written token code is a security red flag); heart icon in the header yes; `in_wishlist` on the product response yes; skip the same-domain cookie idea and rate limiting but document both in the README; remind me what to add on Render.

### What the AI did (auth + wishlist + orders)

- **Dependencies:** `golang.org/x/crypto` pinned to **v0.55.0** and `github.com/golang-jwt/jwt/v5` v5.4.0. The latest x/crypto needs Go 1.26 and silently bumped `go.mod`; pinned so the project (and Render) stay on Go 1.25.
- **`internal/auth`:** `password.go` (bcrypt hash/check, 8–72 chars because bcrypt ignores bytes after 72, `SpendCheckTime` = one dummy bcrypt check for unknown emails so timing doesn't reveal which emails exist); `token.go` (HS256 JWT with `sub`, `email`, `iat`, `exp` = 7 days; parsing only accepts HS256 and requires `exp`).
- **Config:** new `JWT_SECRET`; the API refuses to start if it's missing or shorter than 32 chars (checked in `main.go`, so migrate/seed/checkimages don't need it). Added to `.env.example`.
- **`middleware/auth.go`:** `RequireAuth` (401 without a valid Bearer token) and `OptionalAuth` (product detail: anonymous if no/invalid token); user id passed via request context with a private key type.
- **Handlers:** `auth.go` (register with email normalization + validation, 409 on duplicate email via Postgres error 23505; login with one generic "Invalid email or password"; me), `wishlist.go` (list reuses the store product query; PUT/DELETE are idempotent and return the new `in_wishlist` + `wishlist_count`; 400 bad id, 404 unknown product via FK error 23503), `orders.go` (one joined query grouped in Go; key codes only for **paid** orders; `Cache-Control: no-store`). `products.go`: `in_wishlist` in the detail response.
- **Frontend:** `client.ts` → `request()` with method/body/token + `ApiError`; a request that sent a token and gets 401 logs out. `auth/AuthContext.tsx` (token in localStorage, user read from the token payload for instant UI, validated once with `/api/auth/me`). `RequireAuth` + `utils/redirect.ts` (`safeRedirect` blocks open redirects like `//evil.com`). Pages: `AuthPage` (login/register, Eneba-style panel), `WishlistPage`, `OrdersPage` (paid/pending tags, key in a dashed box). Header: heart → /wishlist, email, Orders, Log out. Product page: heart toggle button (filled when wishlisted; logged out → login and back). Footer links. README: "Possible improvements" (cookie on a shared domain, login rate limiting).
- **Tested (API with curl):** missing/short secret refused; register normalizes email, 409 duplicate, 400 bad email/short/73-char password/bad JSON; same message and same timing (~0.079 s vs 0.078 s) for wrong password vs unknown email; tampered and `alg: none` tokens → 401; garbage token on product page → still 200; wishlist idempotent add, remove, 400/404/401; orders only own, keys hidden for pending.
- **Tested (browser, full click-through):** protected page → login → back; wrong login messages; login persists after reload; heart toggle + count + survives reload; header heart → wishlist, remove; logout; heart while logged out → login → back to product; register (browser blocks short password, server rejects duplicate); expired and forged tokens → logged out; `?redirect=//evil.com` → stays on site; phone widths; no JS errors.
- **Bugs found by testing and fixed:**
  1. Log out on `/wishlist` or `/orders` ended on the login page: `logout()` was applied before the (transition-based) navigation, so RequireAuth redirected first. Fix: both in one `startTransition`.
  2. On the login page, the header's Register link dropped the `?redirect=` target. Fix: on auth pages the header keeps the existing redirect.
  3. "1 people have it" → "1 person has it".
  4. Phone header wrapped when logged in → smaller icons/links on small screens.
- I asked mid-way whether things were really tested (account creation, purchases). Answer: API tested with curl, then the full browser click-through above; there are no real purchases yet because checkout is the next step (orders shown come from the seed).

---

## Session 6 — 2026-12-04: Checkout with Stripe (test mode)

### Prompt (me)

> Last big step: checkout with Stripe in test mode. Show a plan first. A logged-in user clicks Checkout and pays on Stripe's test page. When checkout starts the keys are reserved so nobody else can buy them; abandoned/expired payments put them back on sale (~10 min). The order only becomes paid and keys only get delivered when Stripe confirms via webhook, not when the user lands on the success page. The backend re-checks prices and stock, never trusts the cart. After paying: success page with keys, and the order in My orders. Use the official stripe library. Tell me what to set up in the Stripe dashboard, which keys go in .env and on Render, and how to test webhooks locally.

### AI plan → my answers

Plan: `POST /api/checkout` (transaction: validate, reserve with `FOR UPDATE SKIP LOCKED`, pending order with DB prices, then Stripe session), signed `POST /api/stripe/webhook` (completed → paid + sold, expired → cancelled + released, idempotent), `POST /api/checkout/cancel`, a cleanup safety net, `GET /api/orders/by-session/{id}`, success page that polls. The AI pointed out that Stripe payment pages can't expire sooner than 30 minutes, so a 10-minute reservation could let someone pay for keys already resold.
Me: **30 minutes**; a separate **`FRONTEND_URL`** (CORS_ORIGIN may become a list); limits OK; **don't make the API refuse to start without Stripe keys** (Render redeploys on push and the site would go down), only checkout should answer "payments not configured"; refund on a cancelled order = just log it; no emails, keys shown on the page and always in My orders.

### What the AI did

- **Library:** `github.com/stripe/stripe-go/v87` v87.2.0 (newest major; needs Go 1.24, so the project stays on Go 1.25). Found that the library rejects webhook events from another Stripe API version by default (its train is `endive`); an older account would never get orders marked paid → enabled `IgnoreAPIVersionMismatch` and read only the stable fields (session id, client_reference_id, payment_status) from the raw JSON. Signature and 5-minute timestamp checks stay on.
- **Config:** `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `FRONTEND_URL` are optional; without them the API starts (warning in the log) and checkout/webhook answer 503 "Payments are not configured".
- **`internal/payments`:** a small `Gateway` interface (CreateSession, ExpireSession) + the real Stripe implementation (price_data from DB prices, EUR, product images, `expires_at` = 30 min, `client_reference_id` = order id, customer email).
- **`handlers/reservations.go`:** `reserveOrder` (one transaction; DB prices; `FOR UPDATE SKIP LOCKED`; any shortage → rollback + list of problems), `markOrderPaid` (only from the webhook; idempotent; logs `REFUND NEEDED` if a payment arrives for a cancelled order), `cancelOrder` + `releaseOrderKeys` (keys back to available **and unlinked** from the cancelled order's items — otherwise the UNIQUE index on `order_items.key_id` would block those keys forever), `ReleaseExpiredReservations` (30 min + 5 min grace; runs every minute and before each checkout).
- **`handlers/checkout.go`:** `Create` (limits 20 lines / 1–10 each / no duplicates; 409 with `problems`; Stripe failure → release + 502), `Cancel` (own pending order only; expires the Stripe session first, releases only if that worked), `Webhook`.
- **`orders.go`:** shared `load()` for My orders and `GET /api/orders/by-session/{id}` (own orders only, keys only when paid).
- **Frontend:** cart Checkout (logged out → login → back to cart; 409 → cart fixed to real stock with a message; `?cancelled=` → cancel call + notice; "Prices and stock are confirmed at checkout"); `/checkout/success` polls every 2 s (max ~60 s) and shows keys only once the webhook made the order paid, then empties the cart; `OrderCard` component shared with My orders; cart functions made stable with `useCallback` (+ `limitToStock`).
- **Tested** with a throw-away copy of the backend where the gateway is a fake and a debug route sends **signed** webhooks (library test helper), because api.stripe.com is blocked in the AI's sandbox:
  - API: no keys → site up, checkout 503; fake price in body ignored (total from DB); pending order hides keys; too many → 409 and nothing reserved; validation 400s; no token 401; forged/wrong-secret webhooks 400; paid event with an OLDER API version accepted → paid + keys sold; repeated event no change; other user can't see/cancel; cancel releases and the same key can be bought again; expired webhook; payment for cancelled order → `REFUND NEEDED`; unpaid completion stays pending; cleanup releases 36-min-old, keeps 29-min-old; Stripe down → 502 + released; 5 races for the last key → exactly one winner each time.
  - Browser: logged-out checkout → login → back; redirect to payment page (keys 5 → 3); success page "Confirming…" until the webhook arrives, then keys, cart emptied; same keys in My orders; cancel notice + order cancelled; 409 fixes the cart (and "+" is capped at the real stock after a fix found in the screenshot); no JS errors.
- README: "Payments (Stripe test mode)" section (flow, env vars, dashboard webhook, local CLI).

### Follow-up (me)

> `stripe listen` says: must specify events to forward using --events, --all-snapshot, or --all-thin

### AI answer

Newer Stripe CLI versions require the event list. Use `stripe listen --events checkout.session.completed,checkout.session.expired,checkout.session.async_payment_succeeded,checkout.session.async_payment_failed --forward-to localhost:8080/api/stripe/webhook` (the four events our webhook handles). "Snapshot" events are the classic full events our code reads; "thin" events are a newer minimal format we don't use. README updated.

### Follow-up (me): bug report

> After a checkout with the test card it brings you to the localhost login page. After logging in it shows error 404. If I open the Vercel link again and log in, the game shows purchased with the code, but the item is also still in the cart.

### AI analysis and fix

- **Cause 1 (config + a bad default):** the success/cancel URLs come from `FRONTEND_URL`, which silently defaulted to `http://localhost:5173`. On Render it wasn't set, so Stripe sent the buyer to localhost. The login token is stored per site (localhost ≠ vercel.app), hence the login; the localhost frontend then asked the *local* backend for the order (likely the 404: that order wasn't there).
- **Cause 2 (code weakness):** the cart was only emptied by the success page, so if the buyer never reaches it, bought items stay in the cart.
- The payment itself worked: the webhook marked the order paid and delivered the keys.
- **Fix backend:** no default for `FRONTEND_URL`; checkout is enabled only when both `STRIPE_SECRET_KEY` and `FRONTEND_URL` are set; the startup log says why it's disabled or where Stripe sends buyers back. `POST /api/checkout` also returns `session_id`.
- **Fix frontend:** before redirecting to Stripe the cart saves a note `{sessionId, offerIds}` in localStorage (`cart/pendingCheckout.ts`). A new invisible `PendingCheckoutSync` component checks it on every load/login: paid → remove those offers from the cart; cancelled → forget; pending → keep checking. The cancel link and the success page also clear the note.
- **Tested** (fake-Stripe copy + browser): key set but no FRONTEND_URL → checkout 503 with a clear log line; paid without visiting the success page → bought item removed on the next page load; items added during the payment stay; pending payment changes nothing; cancel keeps the cart; normal success page still works; no JS errors.
- **To do on Render:** set `FRONTEND_URL` to the Vercel URL.

---

## Session 7 — 2026-12-06: Prompt for an independent review

### Prompt (me)

> Checkout works on Vercel now. Please prepare a prompt for a new chat, so that a new AI model could test the website and give reviews.

### What the AI did

Wrote a self-contained review prompt (in the chat reply): project context and stack, the assignment's 7 required parts, URLs (placeholders to fill in), demo login and Stripe test cards, a test plan per feature (store, search, homepage, product page, auth, wishlist, cart/checkout incl. cancel/stock/webhook-only payment, order history, Eneba styling, mobile, accessibility, errors), safe-testing rules (test mode only, no load/DoS, no attacks on Stripe/Render/Neon), a list of intentional limitations not to report as bugs, and a required output format (verdict per requirement, bugs with reproduction steps and severity, design comparison with eneba.com, verified-vs-assumed, top 10 improvements).

---

## Session 8 — 2026-12-06: Independent review received

### Prompt (me)

> (Pasted the full review from another AI model of commit 7c2a74a: scores Store 8, Homepage 7.5, Search 6, Product 7.5, Checkout 6.5, Auth 8, Styling 8; 15 bugs, security table, design vs eneba.com, UX/a11y, code review, top 10 improvements.)

### AI answer (no code changed yet)

Checked the findings against the code. Agreed bugs + causes: #1 retry checkout empties the cart (the user's own pending order holds the keys → 409 → items removed; empty view hides the message) → close the user's own older pending payments before reserving (also fixes stock hoarding); #2 success page calls `clear()` → remove only purchased offers; #3 `//api` = trailing slash in VITE_API_URL → strip in client.ts too; #4 tablet header breakpoint; #6 two tabs → `storage` event; #7/#14 overflow / null byte / ILIKE wildcards → 400 + escaping; #8–#12 wrong texts/links/banner; #13 scroll to top; #15 cosmetics. Search (#5) needs an alias column for "GTA" plus platform/region and threshold tuning. Agreed on tests, README, timeouts/graceful shutdown, error boundary. Partly disagreed: cleanup loop only runs while Render is awake (would lower to 5 min), re-seed token issue is dev-only, "Buy now" adds a second checkout path (skip), pushed git history won't be rewritten.
Proposed batches: A bug fixes, B search, C interview readiness (tests, README...), D optional UX/design. Recommended order A → C → B → D. Waiting for my choice.

### My answer

> Go with your recommendation (A → C → B). Yes to the alias column. After each batch run your tests, push, and tell me in plain words what changed. In C the README must include a "Known issues / next steps" list. From D only: "added to cart" toast, copy button for keys, and the "waking up the server…" message.

### Batch A — bug fixes (done)

- **#1 retry checkout emptied the cart:** `POST /api/checkout` first closes the user's own older pending payments (Stripe page expired first, keys released only if that worked; paid orders are never touched). One user = at most one open checkout (also fixes stock hoarding). The empty-cart view now shows the "Your cart was updated" message.
- **#2 old success page wiped the cart:** order items now include `offer_id`; the success page removes only the bought offers.
- **#3 `//api` redirects:** `client.ts` strips trailing slashes from `VITE_API_URL` (also remove it in Vercel).
- **#4 tablet header overflow:** header breakpoint 860 → 1040px.
- **#6 two tabs lost items:** cart listens to the browser `storage` event.
- **#7 500 errors:** limits with clear 400s (price ≤ 100,000,000 cents, page ≤ 10,000, search ≤ 100 chars) + middleware rejecting NUL bytes (`%00`).
- **#14 wildcards:** `%`, `_`, `\` escaped for ILIKE (`ESCAPE '\'`); platform/region filters use exact case-insensitive match.
- **#8/#9/#10 texts:** cancelled orders say "Not charged"; cancel notice only when the backend really cancelled; "Still confirming your payment" instead of "Payment received".
- **#11** "Best deals" → `sort=discount`. **#12** banner text without a percentage (seed + `migrations/003_fix_banner_text.sql`).
- **#13 scroll:** new `ScrollManager` (new page → top; Back/Forward → restore after content loads).
- **#15:** page title per page (`usePageTitle`), footer shows Log in/Register only when logged out, "This page doesn't exist" for too-high page numbers, friendlier "Product not found".
- **Tested:** API (all bad inputs → 400, wildcards literal, typo search still works, retry-checkout cancels own pending order while others still can't buy, paid order untouched, `offer_id` present) and browser with `VITE_API_URL` ending in `/` (0 `//api` requests; all 15 fixes checked; no overflow 861–1100px; no JS errors). Fixed during testing: the empty-cart warning box used the green "cancelled" style.

### Batch C — interview readiness (done)

- **Go tests (18):** `internal/auth/auth_test.go` (password rules, hash/check, token round trip, wrong secret, tampered payload, `alg: none`, expired token) and `internal/handlers` (escapeLike + 10 database tests: DB prices not browser prices, two buyers racing for the last key ×10, not-enough-stock reserves nothing, only a correctly signed webhook marks paid and repeats change nothing, keys hidden until paid, cancel releases keys for resale, other users can't see/cancel my order, a new checkout closes my older unpaid one, expired reservations go back on sale (29 min kept, 36 min released), bad product-list input → 400 and wildcards literal). Database tests need `TEST_DATABASE_URL` (separate throw-away DB; skipped otherwise; refuse to run if equal to `DATABASE_URL`). Stripe is replaced by a fake implementing the `Gateway` interface, webhooks signed with the stripe-go test helper.
- **Tests verified to catch bugs:** removing `FOR UPDATE SKIP LOCKED` makes the race test fail; computing the total wrongly makes the price test fail.
- **Server:** `http.Server` with read/write/idle timeouts; graceful shutdown on Ctrl+C / SIGTERM (Render deploys) with up to 10 s for running requests (checked: "shutting down…", clean exit). Cleanup interval 1 → 5 minutes.
- **Refactors:** `reserveOrder` returns a `reservation` struct instead of 5 values; product list reuses `queryProducts` (duplicate loop removed); stale MessagePage comment fixed.
- **Frontend:** saved cart entries are validated (broken ones dropped); new `ErrorBoundary` shows "Something went wrong" with "Reload page" / "Clear cart and go home" instead of a blank page (tested with a forced crash and a corrupt cart).
- **README rewritten:** what it is, live links (placeholders for me to fill), features, architecture diagram, stack, structure, key decisions, local setup, env vars, tests, API table, deployment, payments, and **Known issues / next steps**.

### Batch B — search (done)

- **`migrations/004_search_aliases.sql`:** new `search_aliases` column (e.g. "GTA, GTA V, GTA 5", "RDR2", "BG3", "PSN card", "Harry Potter") filled for the demo products (same values in `seed.sql`); a generated `search_text` column (name + aliases + platform + region, kept up to date by Postgres) with a trigram GIN index (replaces the name-only index).
- **Threshold chosen by measuring** `word_similarity` for ~30 queries: 0.45 instead of pg_trgm's default 0.6 finds "hogwrts" (0.55) and "sekro" (0.50) but not noise ("fifa" → "GTA Five" 0.40, "game" 0.40). Aliases take "gta", "rdr2", "bg3", "psn", "harry potter" from ~0.25 to 1.00. Honest limitation: swapped letters ("wicther", 0.40) still aren't found; documented in Known issues with a next step (edit distance via `fuzzystrmatch`).
- **Tested:** new Go test `TestSearchFindsAliasesTyposAndPlatforms` (GTA, "gta 5", rdr2, hogwrts, witchr, harry potter; "steam" ≥ all Steam products; zelda/minecraft/fifa → 0) plus API and header-search browser checks; all Go tests pass. README updated.

### Batch D — selected UX items (done)

- **"Added to cart" toast:** new `ToastProvider` / `useToast` (one toast at a time, 4 s, close button, `aria-live` for screen readers); "Add to cart" shows "<product> (<seller>) added to cart · View cart".
- **Copy button for keys:** `CopyButton` next to every key (success page and My orders) using the Clipboard API; "Copied!" for 2 s, "Select & copy" if the browser blocks the clipboard.
- **"Waking up the server…":** the API client counts requests slower than 4 s and notifies `ServerWakeNotice`, a bar at the bottom explaining the free server is waking up; it disappears when the answers arrive.
- **Tested in the browser:** no notice at normal speed; toast text, auto-hide and "View cart"; clipboard content equals the key; with the API delayed 7 s the notice appeared after 4.4 s and disappeared at 7.2 s when products arrived; phone width without overflow; no JS errors. (My first timing was wrong because the test also slowed Vite's `/src/api/` files; re-measured with only the API delayed.)
- README updated (next steps, cold-start note).

---

## Session 9 — 2026-12-06: Where the transcript lives

### Prompt (me)

> Where did you save the transcript file? Make sure it's in ai-logs/ in the repo and pushed to main.

### AI answer

It was `AI_LOG.md` in the repo root (as asked in session 1). Moved it with `git mv` to `ai-logs/AI_LOG.md` (history kept) and updated the link in `README.md`. From now on, new sessions are appended to `ai-logs/AI_LOG.md`.
