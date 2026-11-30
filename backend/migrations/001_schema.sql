-- 001_schema.sql: creates all tables.
-- Prices are always INTEGER cents (1999 = 19.99 EUR) to avoid float rounding errors.
-- "IF NOT EXISTS" makes the file safe to run again.

CREATE EXTENSION IF NOT EXISTS pg_trgm; -- already enabled on Neon; needed locally

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,             -- bcrypt hash, never the plain password
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS products (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug                 TEXT NOT NULL UNIQUE, -- URL id, e.g. "elden-ring-steam-key-global"
    name                 TEXT NOT NULL,
    type                 TEXT NOT NULL CHECK (type IN ('game', 'dlc', 'gift_card')),
    platform             TEXT NOT NULL,        -- Steam, Xbox Live, GOG, ...
    region               TEXT NOT NULL,        -- GLOBAL, EUROPE, ...
    genres               TEXT[] NOT NULL DEFAULT '{}',
    image_url            TEXT NOT NULL,
    description          TEXT NOT NULL DEFAULT '',
    publisher            TEXT NOT NULL DEFAULT '',
    release_date         DATE,
    original_price_cents INTEGER NOT NULL CHECK (original_price_cents >= 0)
);

CREATE TABLE IF NOT EXISTS sellers (
    id       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name     TEXT NOT NULL UNIQUE,
    rating   NUMERIC(3, 2) NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5), -- e.g. 4.87
    verified BOOLEAN NOT NULL DEFAULT false
);

-- An offer = one seller selling one product at one price.
CREATE TABLE IF NOT EXISTS offers (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id  BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    seller_id   BIGINT NOT NULL REFERENCES sellers (id) ON DELETE CASCADE,
    price_cents INTEGER NOT NULL CHECK (price_cents > 0)
);

-- Composite primary key: the same user cannot wishlist the same product twice.
CREATE TABLE IF NOT EXISTS wishlists (
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, product_id)
);

-- The actual activation codes. Stock of an offer = its keys with status 'available'.
CREATE TABLE IF NOT EXISTS keys (
    id       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    offer_id BIGINT NOT NULL REFERENCES offers (id) ON DELETE CASCADE,
    code     TEXT NOT NULL,
    status   TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'reserved', 'sold'))
);

CREATE TABLE IF NOT EXISTS orders (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id           BIGINT NOT NULL REFERENCES users (id),
    total_cents       INTEGER NOT NULL CHECK (total_cents >= 0),
    status            TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'cancelled')),
    stripe_session_id TEXT,  -- set when the Stripe Checkout session is created
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One row per purchased key. price_cents is copied from the offer at purchase time,
-- so later price changes don't change old orders.
-- key_id is NULL until the Stripe webhook confirms payment and assigns a key.
CREATE TABLE IF NOT EXISTS order_items (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id    BIGINT NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    offer_id    BIGINT NOT NULL REFERENCES offers (id),
    price_cents INTEGER NOT NULL CHECK (price_cents >= 0),
    key_id      BIGINT REFERENCES keys (id)
);

CREATE TABLE IF NOT EXISTS banners (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title     TEXT NOT NULL,
    subtitle  TEXT NOT NULL DEFAULT '',
    image_url TEXT NOT NULL,
    link_url  TEXT NOT NULL,
    position  INTEGER NOT NULL DEFAULT 0, -- display order in the carousel
    active    BOOLEAN NOT NULL DEFAULT true
);

-- ---------- Indexes ----------
-- Postgres does NOT index foreign key columns automatically. These speed up
-- "all offers of a product", "keys of an offer", etc.
CREATE INDEX IF NOT EXISTS offers_product_id_idx     ON offers (product_id);
CREATE INDEX IF NOT EXISTS offers_seller_id_idx      ON offers (seller_id);
CREATE INDEX IF NOT EXISTS keys_offer_id_status_idx  ON keys (offer_id, status);   -- stock counts
CREATE INDEX IF NOT EXISTS wishlists_product_id_idx  ON wishlists (product_id);    -- wishlist_count (PK starts with user_id)
CREATE INDEX IF NOT EXISTS orders_user_id_idx        ON orders (user_id);
CREATE INDEX IF NOT EXISTS order_items_order_id_idx  ON order_items (order_id);

-- Trigram index: lets ILIKE '%term%' and similarity search (typos) on names use an index
-- instead of scanning every product.
CREATE INDEX IF NOT EXISTS products_name_trgm_idx ON products USING GIN (name gin_trgm_ops);
