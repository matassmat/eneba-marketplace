-- seed.sql: demo data for development. Run manually: go run ./cmd/seed
-- (run go run ./cmd/migrate first so the tables exist).
-- WARNING: the TRUNCATE below deletes ALL rows (including real users) so the file
-- can be re-run to get a clean dataset. Do not run it against production data.

TRUNCATE order_items, orders, keys, wishlists, offers, banners, sellers, products, users
    RESTART IDENTITY CASCADE;

-- ---------- Products ----------
-- Images: Steam portrait covers (600x900), https://cdn.akamai.steamstatic.com/steam/apps/{appid}/library_600x900.jpg
INSERT INTO products (slug, name, type, platform, region, genres, image_url, description, publisher, release_date, original_price_cents) VALUES
('the-witcher-3-wild-hunt-gog-key-global', 'The Witcher 3: Wild Hunt', 'game', 'GOG', 'GLOBAL',
 '{RPG,Open World,Adventure}', 'https://cdn.akamai.steamstatic.com/steam/apps/292030/library_600x900.jpg',
 'Become Geralt of Rivia, a monster slayer for hire, in a vast story-driven open world.', 'CD PROJEKT RED', '2015-05-18', 2999),
('cyberpunk-2077-steam-key-global', 'Cyberpunk 2077', 'game', 'Steam', 'GLOBAL',
 '{RPG,Open World,Sci-fi}', 'https://cdn.akamai.steamstatic.com/steam/apps/1091500/library_600x900.jpg',
 'An open-world action-adventure RPG set in the megalopolis of Night City.', 'CD PROJEKT RED', '2020-12-10', 5999),
-- DLCs have no portrait cover on Steam, so Phantom Liberty uses the base game's cover.
('cyberpunk-2077-phantom-liberty-steam-key-global', 'Cyberpunk 2077: Phantom Liberty', 'dlc', 'Steam', 'GLOBAL',
 '{RPG,Sci-fi}', 'https://cdn.akamai.steamstatic.com/steam/apps/1091500/library_600x900.jpg',
 'A spy-thriller expansion for Cyberpunk 2077. Requires the base game.', 'CD PROJEKT RED', '2023-09-26', 2999),
('elden-ring-steam-key-global', 'Elden Ring', 'game', 'Steam', 'GLOBAL',
 '{Action,RPG,Souls-like}', 'https://cdn.akamai.steamstatic.com/steam/apps/1245620/library_600x900.jpg',
 'Rise, Tarnished, and explore the Lands Between in this fantasy action RPG.', 'Bandai Namco', '2022-02-25', 5999),
('elden-ring-steam-key-europe', 'Elden Ring', 'game', 'Steam', 'EUROPE',
 '{Action,RPG,Souls-like}', 'https://cdn.akamai.steamstatic.com/steam/apps/1245620/library_600x900.jpg',
 'Rise, Tarnished, and explore the Lands Between in this fantasy action RPG.', 'Bandai Namco', '2022-02-25', 5999),
('red-dead-redemption-2-steam-key-global', 'Red Dead Redemption 2', 'game', 'Steam', 'GLOBAL',
 '{Action,Adventure,Open World}', 'https://cdn.akamai.steamstatic.com/steam/apps/1174180/library_600x900.jpg',
 'An epic tale of outlaw life in America at the dawn of the modern age.', 'Rockstar Games', '2019-12-05', 5999),
('grand-theft-auto-v-steam-key-global', 'Grand Theft Auto V', 'game', 'Steam', 'GLOBAL',
 '{Action,Open World}', 'https://cdn.akamai.steamstatic.com/steam/apps/271590/library_600x900.jpg',
 'Three criminals, one city: Los Santos. Includes GTA Online.', 'Rockstar Games', '2015-04-14', 2999),
('baldurs-gate-3-steam-key-global', 'Baldur''s Gate 3', 'game', 'Steam', 'GLOBAL',
 '{RPG,Turn-based,Fantasy}', 'https://cdn.akamai.steamstatic.com/steam/apps/1086940/library_600x900.jpg',
 'Gather your party and return to the Forgotten Realms in a story of fellowship and betrayal.', 'Larian Studios', '2023-08-03', 5999),
('hogwarts-legacy-steam-key-europe', 'Hogwarts Legacy', 'game', 'Steam', 'EUROPE',
 '{Action,RPG,Open World}', 'https://cdn.akamai.steamstatic.com/steam/apps/990080/library_600x900.jpg',
 'Experience Hogwarts in the 1800s in this open-world action RPG.', 'Warner Bros. Games', '2023-02-10', 5999),
('stardew-valley-steam-key-global', 'Stardew Valley', 'game', 'Steam', 'GLOBAL',
 '{Simulation,RPG,Indie}', 'https://cdn.akamai.steamstatic.com/steam/apps/413150/library_600x900.jpg',
 'Inherit your grandfather''s old farm plot and build the farm of your dreams.', 'ConcernedApe', '2016-02-26', 1399),
('hades-steam-key-global', 'Hades', 'game', 'Steam', 'GLOBAL',
 '{Roguelike,Action,Indie}', 'https://cdn.akamai.steamstatic.com/steam/apps/1145360/library_600x900.jpg',
 'Defy the god of the dead as you hack and slash out of the Underworld.', 'Supergiant Games', '2020-09-17', 2499),
('hollow-knight-steam-key-global', 'Hollow Knight', 'game', 'Steam', 'GLOBAL',
 '{Metroidvania,Action,Indie}', 'https://cdn.akamai.steamstatic.com/steam/apps/367520/library_600x900.jpg',
 'Forge your own path through a vast ruined kingdom of insects and heroes.', 'Team Cherry', '2017-02-24', 1499),
('terraria-steam-key-global', 'Terraria', 'game', 'Steam', 'GLOBAL',
 '{Sandbox,Adventure,Indie}', 'https://cdn.akamai.steamstatic.com/steam/apps/105600/library_600x900.jpg',
 'Dig, fight, explore, build! A 2D sandbox adventure.', 'Re-Logic', '2011-05-16', 999),
('sekiro-shadows-die-twice-steam-key-global', 'Sekiro: Shadows Die Twice', 'game', 'Steam', 'GLOBAL',
 '{Action,Souls-like}', 'https://cdn.akamai.steamstatic.com/steam/apps/814380/library_600x900.jpg',
 'Carve your own clever path to vengeance as the one-armed wolf.', 'Activision', '2019-03-22', 5999),
('dark-souls-iii-steam-key-global', 'Dark Souls III', 'game', 'Steam', 'GLOBAL',
 '{Action,RPG,Souls-like}', 'https://cdn.akamai.steamstatic.com/steam/apps/374320/library_600x900.jpg',
 'As fires fade and the world falls into ruin, journey into a universe filled with colossal enemies.', 'Bandai Namco', '2016-04-11', 5999),
('monster-hunter-world-steam-key-global', 'Monster Hunter: World', 'game', 'Steam', 'GLOBAL',
 '{Action,RPG,Co-op}', 'https://cdn.akamai.steamstatic.com/steam/apps/582010/library_600x900.jpg',
 'Hunt giant monsters in a living, breathing ecosystem, alone or with friends.', 'Capcom', '2018-08-09', 2999),
('resident-evil-4-steam-key-global', 'Resident Evil 4', 'game', 'Steam', 'GLOBAL',
 '{Horror,Action}', 'https://cdn.akamai.steamstatic.com/steam/apps/2050650/library_600x900.jpg',
 'A reimagining of the 2005 survival horror classic: rescue the president''s daughter.', 'Capcom', '2023-03-24', 3999),
('forza-horizon-5-xbox-live-key-global', 'Forza Horizon 5', 'game', 'Xbox Live', 'GLOBAL',
 '{Racing,Open World}', 'https://cdn.akamai.steamstatic.com/steam/apps/1551360/library_600x900.jpg',
 'Explore the vibrant open-world landscapes of Mexico in the ultimate driving adventure.', 'Xbox Game Studios', '2021-11-09', 5999),
('sea-of-thieves-xbox-live-key-global', 'Sea of Thieves', 'game', 'Xbox Live', 'GLOBAL',
 '{Adventure,Multiplayer}', 'https://cdn.akamai.steamstatic.com/steam/apps/1172620/library_600x900.jpg',
 'Set sail on a pirate adventure with your crew in a shared world.', 'Xbox Game Studios', '2020-06-03', 3999),
('it-takes-two-steam-key-global', 'It Takes Two', 'game', 'Steam', 'GLOBAL',
 '{Co-op,Adventure,Platformer}', 'https://cdn.akamai.steamstatic.com/steam/apps/1426210/library_600x900.jpg',
 'A genre-bending co-op adventure built purely for two players.', 'Electronic Arts', '2021-03-26', 3999);

-- Gift cards: no Steam app page, so the image is a generated placeholder
-- (placehold.co, 600x840 = the same 5:7 ratio as the product cards). original_price = face value.
INSERT INTO products (slug, name, type, platform, region, genres, image_url, description, publisher, release_date, original_price_cents) VALUES
('steam-gift-card-20-eur-europe', 'Steam Gift Card 20 EUR', 'gift_card', 'Steam', 'EUROPE', '{}',
 'https://placehold.co/600x840/171a21/ffffff/png?text=Steam+Gift+Card+20+EUR',
 'Adds 20 EUR to your Steam Wallet. Works only for EUR Steam accounts.', 'Valve', NULL, 2000),
('steam-gift-card-50-eur-europe', 'Steam Gift Card 50 EUR', 'gift_card', 'Steam', 'EUROPE', '{}',
 'https://placehold.co/600x840/171a21/ffffff/png?text=Steam+Gift+Card+50+EUR',
 'Adds 50 EUR to your Steam Wallet. Works only for EUR Steam accounts.', 'Valve', NULL, 5000),
('xbox-gift-card-25-eur-europe', 'Xbox Gift Card 25 EUR', 'gift_card', 'Xbox Live', 'EUROPE', '{}',
 'https://placehold.co/600x840/107c10/ffffff/png?text=Xbox+Gift+Card+25+EUR',
 'Adds 25 EUR to your Microsoft account for games, apps and Game Pass.', 'Microsoft', NULL, 2500),
('playstation-store-gift-card-20-eur-europe', 'PlayStation Store Gift Card 20 EUR', 'gift_card', 'PSN', 'EUROPE', '{}',
 'https://placehold.co/600x840/003791/ffffff/png?text=PlayStation+Store+20+EUR',
 'Adds 20 EUR to your PlayStation Network wallet.', 'Sony Interactive Entertainment', NULL, 2000);

-- Other names people search for (same values as migrations/004_search_aliases.sql).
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

-- ---------- Sellers ----------
INSERT INTO sellers (name, rating, verified) VALUES
('KeyKingdom', 4.92, true),
('GameVault',  4.75, true),
('PixelDeals', 4.31, false),
('BudgetKeys', 3.88, false);

-- ---------- Offers ----------
-- Every product gets an offer from each seller EXCEPT one (=> 3 offers),
-- and every third product also skips a second seller (=> 2 offers).
-- Games/DLC: price = 50%..79% of the original price.
-- Gift cards sell close to face value: 95%..102%.
-- Both rounded down to whole euros + 0.99 (deterministic, no random()).
INSERT INTO offers (product_id, seller_id, price_cents)
SELECT p.id,
       s.id,
       CASE WHEN p.type = 'gift_card'
            THEN (p.original_price_cents * (95 + (p.id * 7 + s.id * 13) % 8) / 100) / 100 * 100 + 99
            ELSE (p.original_price_cents * (50 + (p.id * 7 + s.id * 13) % 30) / 100) / 100 * 100 + 99
       END
FROM products p
CROSS JOIN sellers s
WHERE s.id <> (p.id % 4) + 1                           -- skip one seller per product
  AND NOT (p.id % 3 = 0 AND s.id = ((p.id + 1) % 4) + 1) -- skip a second one for every 3rd product
ORDER BY p.id, s.id;

-- ---------- Keys ----------
-- 5 fake keys per offer, format XXXXX-XXXXX-XXXXX, all available.
INSERT INTO keys (offer_id, code, status)
SELECT o.id,
       upper(substr(md5(random()::text), 1, 5) || '-' ||
             substr(md5(random()::text), 1, 5) || '-' ||
             substr(md5(random()::text), 1, 5)),
       'available'
FROM offers o
CROSS JOIN generate_series(1, 5);

-- Demo of "from price only counts offers with stock": the cheapest Elden Ring
-- (GLOBAL) offer is sold out, so its from price is the 2nd cheapest offer.
UPDATE keys SET status = 'sold'
WHERE offer_id = (
    SELECT o.id FROM offers o
    JOIN products p ON p.id = o.product_id
    WHERE p.slug = 'elden-ring-steam-key-global'
    ORDER BY o.price_cents, o.id
    LIMIT 1
);

-- Past sales, so the "Best sellers" block has data: every offer sells 0-3 of its
-- 5 keys (deterministic: (offer id * 7) % 4). row_number() numbers the keys
-- 1..5 inside each offer, and we mark the first N of them as sold.
UPDATE keys SET status = 'sold'
WHERE id IN (
    SELECT id FROM (
        SELECT k.id, k.offer_id,
               row_number() OVER (PARTITION BY k.offer_id ORDER BY k.id) AS n
        FROM keys k
    ) numbered
    WHERE n <= (offer_id * 7) % 4
);

-- ---------- Users ----------
-- Every demo user's password is: password123 (bcrypt hash, cost 10)
INSERT INTO users (email, password_hash) VALUES
('alice@example.com', '$2a$10$mJVLr8y9tggZbX3WidE7Lu/8rYsAxHGK.nhJ0xxPhDG7dCXF1B766'),
('bob@example.com',   '$2a$10$mJVLr8y9tggZbX3WidE7Lu/8rYsAxHGK.nhJ0xxPhDG7dCXF1B766'),
('carol@example.com', '$2a$10$mJVLr8y9tggZbX3WidE7Lu/8rYsAxHGK.nhJ0xxPhDG7dCXF1B766'),
('dave@example.com',  '$2a$10$mJVLr8y9tggZbX3WidE7Lu/8rYsAxHGK.nhJ0xxPhDG7dCXF1B766'),
('eve@example.com',   '$2a$10$mJVLr8y9tggZbX3WidE7Lu/8rYsAxHGK.nhJ0xxPhDG7dCXF1B766');

-- ---------- Orders (past purchases) ----------
-- Every sold key belongs to a paid order, exactly like after a real checkout,
-- so the data stays consistent. To keep it simple: one order per sold key.
-- Buyer = one of the 5 users (ids are 1..5 thanks to RESTART IDENTITY),
-- date = spread over the last 30 days.
-- stripe_session_id gets a fake, unique value 'cs_test_seed_<key id>'; step 2
-- uses it to find which order belongs to which key.
INSERT INTO orders (user_id, total_cents, status, stripe_session_id, created_at)
SELECT 1 + k.id % 5,
       o.price_cents,
       'paid',
       'cs_test_seed_' || k.id,
       now() - (k.id % 30) * interval '1 day'
FROM keys k
JOIN offers o ON o.id = k.offer_id
WHERE k.status = 'sold';

-- Step 2: one order_item per order, pointing to the sold key and its offer.
INSERT INTO order_items (order_id, offer_id, price_cents, key_id)
SELECT ord.id, k.offer_id, ord.total_cents, k.id
FROM orders ord
JOIN keys k ON ord.stripe_session_id = 'cs_test_seed_' || k.id;

-- ---------- Wishlists ----------
-- Each (user, product) pair has a ~35% chance to be wishlisted.
INSERT INTO wishlists (user_id, product_id)
SELECT u.id, p.id
FROM users u
CROSS JOIN products p
WHERE random() < 0.35;

-- ---------- Banners ----------
-- The homepage hero shows the first active banner (by position) large and the
-- rest as tall tiles, so banner 1 uses a wide "library_hero" image and the
-- tiles use portrait covers. The last banner is inactive: the API must hide it.
-- link_url = a frontend route (/product/<slug>).
INSERT INTO banners (title, subtitle, image_url, link_url, position, active) VALUES
('Elden Ring', 'Rise, Tarnished. Keys from trusted sellers',
 'https://cdn.akamai.steamstatic.com/steam/apps/1245620/library_hero.jpg', '/product/elden-ring-steam-key-global', 1, true),
('Baldur''s Gate 3', 'Game of the Year at the best price',
 'https://cdn.akamai.steamstatic.com/steam/apps/1086940/library_600x900.jpg', '/product/baldurs-gate-3-steam-key-global', 2, true),
('Cyberpunk 2077: Phantom Liberty', 'The spy-thriller expansion is here',
 'https://cdn.akamai.steamstatic.com/steam/apps/1091500/library_600x900.jpg', '/product/cyberpunk-2077-phantom-liberty-steam-key-global', 3, true),
('Hogwarts Legacy', 'Your wizarding adventure starts here',
 'https://cdn.akamai.steamstatic.com/steam/apps/990080/library_600x900.jpg', '/product/hogwarts-legacy-steam-key-europe', 4, true),
('Hades', 'Old summer sale banner (inactive, must not be shown)',
 'https://cdn.akamai.steamstatic.com/steam/apps/1145360/library_600x900.jpg', '/product/hades-steam-key-global', 5, false);
