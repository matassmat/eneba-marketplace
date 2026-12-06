-- 004_search_aliases.sql: better search.
-- 1) search_aliases: other names people type, e.g. "GTA 5" for Grand Theft Auto V.
--    Typo matching can't turn "GTA" into "Grand Theft Auto", so we store it.
-- 2) search_text: everything search should look at (name, aliases, platform,
--    region) in one column. GENERATED ... STORED = Postgres keeps it up to date
--    by itself whenever one of those columns changes.
-- 3) A trigram index on search_text (replaces the one on name only).

ALTER TABLE products ADD COLUMN IF NOT EXISTS search_aliases TEXT NOT NULL DEFAULT '';

ALTER TABLE products ADD COLUMN IF NOT EXISTS search_text TEXT
    GENERATED ALWAYS AS (name || ' ' || search_aliases || ' ' || platform || ' ' || region) STORED;

CREATE INDEX IF NOT EXISTS products_search_text_trgm_idx ON products USING GIN (search_text gin_trgm_ops);
DROP INDEX IF EXISTS products_name_trgm_idx;

-- Aliases for the existing demo products (seed.sql sets the same values).
UPDATE products p SET search_aliases = a.aliases
FROM (VALUES
    ('the-witcher-3-wild-hunt-gog-key-global', 'Witcher 3, TW3'),
    ('cyberpunk-2077-steam-key-global', 'CP2077, CP 2077'),
    ('cyberpunk-2077-phantom-liberty-steam-key-global', 'CP2077 DLC, Cyberpunk DLC'),
    ('elden-ring-steam-key-global', 'ER'),
    ('elden-ring-steam-key-europe', 'ER'),
    ('red-dead-redemption-2-steam-key-global', 'RDR2, RDR 2, Red Dead 2'),
    ('grand-theft-auto-v-steam-key-global', 'GTA, GTA V, GTA 5, GTA Five, GTAV, GTA5'),
    ('baldurs-gate-3-steam-key-global', 'BG3, Baldurs Gate 3'),
    ('hogwarts-legacy-steam-key-europe', 'Harry Potter'),
    ('hollow-knight-steam-key-global', 'HK'),
    ('sekiro-shadows-die-twice-steam-key-global', 'Sekiro'),
    ('dark-souls-iii-steam-key-global', 'Dark Souls 3, DS3'),
    ('monster-hunter-world-steam-key-global', 'MHW, MH World'),
    ('resident-evil-4-steam-key-global', 'RE4, Resident Evil 4 Remake'),
    ('forza-horizon-5-xbox-live-key-global', 'FH5, Forza 5'),
    ('sea-of-thieves-xbox-live-key-global', 'SoT'),
    ('steam-gift-card-20-eur-europe', 'Steam Wallet, Steam card'),
    ('steam-gift-card-50-eur-europe', 'Steam Wallet, Steam card'),
    ('xbox-gift-card-25-eur-europe', 'Microsoft gift card, Xbox card'),
    ('playstation-store-gift-card-20-eur-europe', 'PSN card, PlayStation Network, PS Store')
) AS a(slug, aliases)
WHERE p.slug = a.slug;
