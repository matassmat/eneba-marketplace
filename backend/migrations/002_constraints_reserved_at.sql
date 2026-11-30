-- 002_constraints_reserved_at.sql: extra safety rules + key reservation time.
-- Written so it can run many times (IF NOT EXISTS), like 001.
-- A UNIQUE index enforces uniqueness exactly like a UNIQUE constraint, but
-- CREATE UNIQUE INDEX supports IF NOT EXISTS (ADD CONSTRAINT does not).

-- One key can be sold only once. NULLs are not considered equal, so many
-- order_items can still have key_id = NULL while waiting for the webhook.
CREATE UNIQUE INDEX IF NOT EXISTS order_items_key_id_uniq ON order_items (key_id);

-- One Stripe Checkout session belongs to one order, so a repeated webhook
-- cannot be matched to (and processed for) two orders.
CREATE UNIQUE INDEX IF NOT EXISTS orders_stripe_session_id_uniq ON orders (stripe_session_id);

-- A seller has at most one offer per product (they change its price instead).
CREATE UNIQUE INDEX IF NOT EXISTS offers_product_seller_uniq ON offers (product_id, seller_id);
-- The index above starts with product_id, so it also serves "offers of a product".
-- The old single-column index is now redundant.
DROP INDEX IF EXISTS offers_product_id_idx;

-- The same activation code can't exist twice.
CREATE UNIQUE INDEX IF NOT EXISTS keys_code_uniq ON keys (code);

-- When a key was reserved during checkout. Lets us later release keys from
-- abandoned checkouts (e.g. status 'reserved' AND reserved_at < now() - 30 min).
ALTER TABLE keys ADD COLUMN IF NOT EXISTS reserved_at TIMESTAMPTZ;
