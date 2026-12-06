-- 003_fix_banner_text.sql: data fix. The Elden Ring banner promised
-- "up to 40% off", but the real discount depends on the offers in stock
-- (it was 30%). Banner text shouldn't contain numbers that can become wrong.
UPDATE banners
SET subtitle = 'Rise, Tarnished. Keys from trusted sellers'
WHERE subtitle = 'Rise, Tarnished. Now up to 40% off';
