-- Year-one data volume for the EXPLAIN probe: about 5k products, 20k buyers, 200k orders and 1M notifications, with
-- the tables around them. Run after the migrations, before the E2E. Ids are uuidv7 in creation order, as in the app.
\set ON_ERROR_STOP on
SET synchronous_commit = off;

CREATE TEMP TABLE seed_now AS SELECT (extract(epoch FROM clock_timestamp()) * 1e9)::bigint AS ns;
CREATE TEMP TABLE seed_seller AS SELECT id FROM users WHERE role = 'seller' ORDER BY created_at LIMIT 1;

-- sellers (staff) and buyers
INSERT INTO users (role, status, name, mobile_phone, mobile_phone_confirmed_at, username, encrypted_password, photo,
  user_level, referral_code, points, wallet, created_at, updated_at)
SELECT 'seller', 'active', 'Staf ' || i, '+6285700' || lpad(i::text, 6, '0'), n.ns, 'staf' || i, 'x', 'seller-default.png',
  'staff', '', NULL, NULL, n.ns - i * 1000000000::bigint, n.ns
FROM generate_series(1, 5) i, seed_now n;

INSERT INTO users (role, status, name, mobile_phone, mobile_phone_confirmed_at, username, encrypted_password, photo,
  user_level, referral_code, points, wallet, unread_notifications, created_at, updated_at)
SELECT 'buyer', CASE WHEN i % 200 = 0 THEN 'deactivated' ELSE 'active' END, 'Pembeli ' || i,
  '+6285711' || lpad(i::text, 6, '0'), n.ns, 'pembeli' || i, 'x', 'buyer-default.png', 'buyer', 'R' || lpad(i::text, 7, '0'),
  (i * 37) % 5000, (i * 53) % 200000, 10, n.ns - (365 - i % 365) * 86400000000000::bigint, n.ns
FROM generate_series(1, 20000) i, seed_now n;
CREATE TEMP TABLE seed_buyers AS
  SELECT id, row_number() OVER (ORDER BY id) AS n FROM users WHERE role = 'buyer' AND username LIKE 'pembeli%';
CREATE UNIQUE INDEX ON seed_buyers (n);
ANALYZE seed_buyers;

-- catalogue: 30 categories, 5,000 products with 2-3 variants each
INSERT INTO product_categories (record_status, name, description, photo, created_by, created_at, updated_by, updated_at)
SELECT 0, 'Kategori ' || i, 'Kategori nomor ' || i, 'product-category-default.png', s.id, n.ns, s.id, n.ns
FROM generate_series(1, 30) i, seed_now n, seed_seller s;
CREATE TEMP TABLE seed_categories AS
  SELECT id, name, row_number() OVER (ORDER BY id) AS n FROM product_categories WHERE name LIKE 'Kategori %';

INSERT INTO products (record_status, product_category_id, product_category_name, name, photo, description, ready_stock,
  pinned, hits, lowest_selling_price, orders_30_days, created_by, created_at, updated_by, updated_at)
SELECT CASE WHEN i % 50 = 0 THEN 1 ELSE 0 END, c.id, c.name,
  (ARRAY['Bayam', 'Kangkung', 'Wortel', 'Ayam', 'Daging Sapi', 'Ikan Tongkol', 'Tahu', 'Tempe', 'Bawang Merah', 'Cabai'])[1 + i % 10]
    || ' Segar ' || i,
  'product-default.png', 'Produk segar nomor ' || i || ' untuk dapur rumah', i % 7 <> 0, i % 100 = 0, (i * 13) % 1000,
  1000 + (i % 50) * 1000, (i * 7) % 300, s.id, n.ns - (5000 - i) * 60000000000::bigint, s.id, n.ns
FROM generate_series(1, 5000) i
  JOIN seed_categories c ON c.n = 1 + i % 30, seed_now n, seed_seller s;
CREATE TEMP TABLE seed_products AS
  SELECT id, name, photo, ready_stock, product_category_id, product_category_name, row_number() OVER (ORDER BY id) AS n
  FROM products WHERE name LIKE '% Segar %';
CREATE UNIQUE INDEX ON seed_products (n);
ANALYZE seed_products;

INSERT INTO product_variants (record_status, product_category_id, product_category_name, product_id, product_name,
  product_photo, product_ready_stock, stock_unit, weight_in_grams, cost_price, selling_price, discount_type, discount_rate,
  discount_minimum_quantity, discount_amount, sale_price, description, created_by, created_at, updated_by, updated_at)
SELECT 0, p.product_category_id, p.product_category_name, p.id, p.name, p.photo, p.ready_stock,
  (ARRAY['ikat', 'kg', '500 g', 'ekor', 'bungkus'])[1 + (p.n + v) % 5], 250 * v, 800 + (p.n % 50) * 900,
  1000 + (p.n % 50) * 1000 + v * 500, 0, 0, 0, 0, 1000 + (p.n % 50) * 1000 + v * 500, '', s.id, n.ns, s.id, n.ns
FROM seed_products p, generate_series(0, 2) v, seed_now n, seed_seller s
WHERE v < 2 + p.n % 2;
CREATE TEMP TABLE seed_variants AS
  SELECT pv.id, pv.product_id, pv.product_name, pv.product_photo, pv.stock_unit, pv.cost_price, pv.selling_price,
    pv.product_category_id, pv.product_category_name, row_number() OVER (ORDER BY pv.id) AS n
  FROM product_variants pv JOIN seed_products p ON p.id = pv.product_id;
CREATE UNIQUE INDEX ON seed_variants (n);
ANALYZE seed_variants;

-- addresses and carts (one open cart per buyer; a quarter with items)
INSERT INTO delivery_addresses (record_status, user_id, origin_longitude, origin_latitude, destination_longitude,
  destination_latitude, distance_meters, distance_km, street_address, street_address_note, label, main, created_at, updated_at)
SELECT 0, b.id, '98.6722', '3.5952', (98.6 + (b.n % 1000) / 10000.0)::text, (3.5 + (b.n % 997) / 10000.0)::text,
  1000 + b.n % 9000, 1 + b.n % 9, 'Jl. Contoh No. ' || b.n || ', Medan', '', 'Rumah', true, n.ns, n.ns
FROM seed_buyers b, seed_now n;

INSERT INTO carts (user_id, created_at, updated_at) SELECT b.id, n.ns, n.ns FROM seed_buyers b, seed_now n;
INSERT INTO cart_items (cart_id, product_variant_id, product_category_id, product_category_name, product_id, product_name,
  product_photo, product_ready_stock, stock_unit, cost_price, selling_price, discount_type, discount_rate,
  discount_minimum_quantity, discount_amount, sale_price, description, quantity, note, created_at, updated_at)
SELECT c.id, v.id, v.product_category_id, v.product_category_name, v.product_id, v.product_name, v.product_photo, true,
  v.stock_unit, v.cost_price, v.selling_price, 0, 0, 0, 0, v.selling_price, '', 1 + k, '', n.ns, n.ns
FROM seed_buyers b JOIN carts c ON c.user_id = b.id, generate_series(0, 2) k, seed_now n,
  LATERAL (SELECT * FROM seed_variants WHERE seed_variants.n = 1 + (b.n * 31 + k * 977) % 12500) v
WHERE b.n % 4 = 0;

-- 200,000 orders over the year (10 per buyer), each with 4 items, in a closed cart of its own
CREATE TEMP TABLE seed_orders AS
SELECT o, b.id AS user_id, 1 + (o - 1) / 20000 AS round_no,
  (SELECT ns FROM seed_now) - ((200000 - o)::bigint * 157680000000) AS created_at,
  CASE WHEN o > 199000 THEN 0 WHEN o > 198500 THEN 1 WHEN o > 198000 THEN 3 WHEN o > 197500 THEN 4
       WHEN o % 25 = 0 THEN 8 ELSE 7 END AS status
FROM generate_series(1, 200000) o JOIN seed_buyers b ON b.n = 1 + (o * 7919) % 20000;

INSERT INTO carts (deleted_user_id, created_at, updated_at)
SELECT user_id, created_at, created_at FROM seed_orders ORDER BY o;
CREATE TEMP TABLE seed_order_carts AS
  SELECT id, row_number() OVER (ORDER BY id) AS o FROM carts WHERE user_id IS NULL AND deleted_user_id IS NOT NULL;
CREATE UNIQUE INDEX ON seed_order_carts (o);

INSERT INTO transactions (reordered, user_id, cart_id, reference_number, status, sub_status, recipient_name,
  recipient_mobile_phone, buyer_note, shopping_cost, referrer_points, referee_points, voucher_discount, promotion_discount,
  points_discounted, points_discount, wallet_discounted, wallet_amount, wallet_discount, discounted_shopping_cost,
  delivery_estimated_cost, discounted_delivery_estimated_cost, delivery_address_id, delivery_destination_latitude,
  delivery_destination_longitude, delivery_distance_km, delivery_street_address, delivery_street_address_note,
  delivery_instruction, delivery_datetime, payment_amount, payment_due_date, payment_channel_id, payment_channel_name,
  payment_gateway, payment_reference, payment_type, payment_status, created_at, updated_at, paid_at, cancelled_at,
  processed_at, shipped_at, completed_at, revised_shopping_cost, revised_discounted_shopping_cost, revised_payment_amount,
  revision_refund, cancellation_refund, points_refund, delivery_actual_cost)
SELECT false, so.user_id, c.id, 'LP' || lpad(so.o::text, 10, '0'), so.status, 0, 'Pembeli', '+6285711000001', '', 80000,
  0, 0, 0, 0, false, 0, false, 0, 0, 80000, 10000, 10000, a.id, a.destination_latitude, a.destination_longitude,
  a.distance_km, a.street_address, '', '', so.created_at + 86400000000000, 90000, so.created_at + 3600000000000,
  (SELECT id FROM payment_channels ORDER BY id LIMIT 1), 'QRIS', 1, 'txn_seed_' || so.o, 1,
  CASE WHEN so.status = 0 THEN 0 WHEN so.status = 8 THEN 3 ELSE 1 END, so.created_at, so.created_at,
  CASE WHEN so.status IN (1, 3, 4, 7) THEN so.created_at + 600000000000 END,
  CASE WHEN so.status = 8 THEN so.created_at + 3600000000000 END,
  CASE WHEN so.status IN (3, 4, 7) THEN so.created_at + 7200000000000 END,
  CASE WHEN so.status IN (4, 7) THEN so.created_at + 36000000000000 END,
  CASE WHEN so.status = 7 THEN so.created_at + 172800000000000 END,
  80000, 80000, 90000, 0, 0, 0, 10000
FROM seed_orders so JOIN seed_order_carts c ON c.o = so.o JOIN delivery_addresses a ON a.user_id = so.user_id
ORDER BY so.o;

INSERT INTO transaction_items (transaction_id, product_variant_id, product_id, product_name, product_photo, stock_unit,
  cost_price, selling_price, discount_minimum_quantity, discount_amount, quantity, subtotal, buyer_note, revised_quantity,
  revised_subtotal, revision_note, out_of_stock)
SELECT t.id, v.id, v.product_id, v.product_name, v.product_photo, v.stock_unit, v.cost_price, v.selling_price, 0, 0, 2,
  v.selling_price * 2, '', 2, v.selling_price * 2, '', false
FROM transactions t JOIN seed_order_carts c ON c.id = t.cart_id, generate_series(0, 3) k,
  LATERAL (SELECT * FROM seed_variants WHERE seed_variants.n = 1 + (c.o * 13 + k * 3089) % 12500) v;

-- money and points: 100k wallet rows, 300k point rows, 2k payouts
INSERT INTO wallets (user_id, wallet_transfer_type, transaction_id, amount, description, created_at)
SELECT t.user_id, 0, t.id, -5000, 'Potongan dompet transaksi ' || t.reference_number, t.created_at
FROM transactions t WHERE t.reference_number LIKE 'LP%' AND right(t.reference_number, 1) IN ('0', '5');
INSERT INTO points (record_status, point_type, user_id, amount, transaction_id, description, created_at, updated_at)
SELECT 0, k % 3, t.user_id, 10 + k, t.id, 'Poin transaksi ' || t.reference_number, t.created_at, t.created_at
FROM transactions t, generate_series(0, 2) k WHERE t.reference_number LIKE 'LP%' AND t.status = 7
  AND right(t.reference_number, 1) <> '9';
INSERT INTO payouts (user_id, status, amount, bank_name, bank_account_number, bank_account_holder, created_at, updated_at)
SELECT b.id, CASE WHEN b.n % 10 = 0 THEN 0 ELSE 1 END, 50000, 'BCA', '123' || b.n, 'Pembeli ' || b.n, n.ns, n.ns
FROM seed_buyers b, seed_now n WHERE b.n % 10 = 0 OR b.n % 10 = 1 AND b.n <= 10000;

-- 1M notifications (50 per buyer, the newest 10 unread)
INSERT INTO notifications (user_id, notification_type, link, link_id, subject, body, params, created_by, created_at,
  queued_at, sent_at, read_at)
SELECT b.id, (ARRAY['transaction', 'other', 'voucher', 'wallet'])[1 + k % 4], NULL, NULL, 'Info ' || k,
  'Isi pemberitahuan ' || k, '{}'::jsonb, s.id, n.ns - (50 - k) * 3600000000000::bigint,
  n.ns - (50 - k) * 3600000000000::bigint, n.ns - (50 - k) * 3600000000000::bigint,
  CASE WHEN k <= 40 THEN n.ns END
FROM generate_series(1, 50) k, seed_buyers b, seed_now n, seed_seller s
ORDER BY k, b.n;

-- sign-ins and devices
INSERT INTO json_web_tokens (user_id, user_agent, created_at, expired_at)
SELECT b.id, 'okhttp', n.ns, n.ns + 86400000000000 FROM seed_buyers b, seed_now n;
INSERT INTO notification_targets (user_id, json_web_token_id, firebase_installation_id, created_at, updated_at)
SELECT j.user_id, j.id, 'fid-' || j.id, j.created_at, j.created_at
FROM json_web_tokens j JOIN seed_buyers b ON b.id = j.user_id;

-- vouchers, promotions, gifts
INSERT INTO vouchers (record_status, voucher_type, target_audience, code, photo, name, discount, minimum_purchase,
  quota_per_buyer, effective_start_time, effective_end_time, effective_start_date, effective_end_date, description,
  created_by, created_at, updated_by, updated_at)
SELECT 0, i % 2, i % 2, 'HEMAT' || i, 'voucher-default.png', 'Voucher ' || i, 5000, 50000, 1, 0, 86399000000000,
  n.ns - 30 * 86400000000000::bigint, n.ns + 30 * 86400000000000::bigint, 'Voucher nomor ' || i, s.id, n.ns, s.id, n.ns
FROM generate_series(1, 50) i, seed_now n, seed_seller s;
INSERT INTO vouchers_users (voucher_id, user_id, created_at)
SELECT v.id, b.id, n.ns FROM (SELECT id, row_number() OVER (ORDER BY id) AS n FROM vouchers WHERE code LIKE 'HEMAT%') v
  JOIN seed_buyers b ON b.n % 50 = v.n - 1, seed_now n;
INSERT INTO vouchers_excluded_products (voucher_id, product_id, created_at)
SELECT v.id, p.id, n.ns FROM (SELECT id, row_number() OVER (ORDER BY id) AS n FROM vouchers WHERE code LIKE 'HEMAT%') v
  JOIN seed_products p ON p.n % 25 = 0 AND p.n <= 100 + v.n, seed_now n;

INSERT INTO promotions (record_status, promotion_type, name, code, description, discount, quota_per_buyer,
  effective_start_date, effective_end_date, created_by, created_at, updated_by, updated_at)
SELECT 0, 1, 'Promo produk ' || i, NULL, 'Promo nomor ' || i, 0, 1, n.ns - 7 * 86400000000000::bigint,
  n.ns + 7 * 86400000000000::bigint, s.id, n.ns, s.id, n.ns
FROM generate_series(1, 20) i, seed_now n, seed_seller s;
INSERT INTO promotion_items (record_status, promotion_id, product_category_id, product_category_name, product_id,
  product_name, product_photo, product_ready_stock, product_variant_id, stock_unit, weight_in_grams, cost_price,
  selling_price, discount_type, discount_rate, discount_minimum_quantity, discount_amount, sale_price, promotion_discount,
  promo_price, description, max_quantity_per_buyer, total_quantity, effective_start_date, effective_end_date, created_by,
  created_at, updated_by, updated_at)
SELECT 0, pr.id, v.product_category_id, v.product_category_name, v.product_id, v.product_name, v.product_photo, true, v.id,
  v.stock_unit, 250, v.cost_price, v.selling_price, 0, 0, 0, 0, v.selling_price, 500, v.selling_price - 500, '', 2, 1000,
  pr.effective_start_date, pr.effective_end_date, s.id, n.ns, s.id, n.ns
FROM (SELECT *, row_number() OVER (ORDER BY id) AS n FROM promotions WHERE name LIKE 'Promo produk %') pr
  JOIN seed_variants v ON v.n BETWEEN (pr.n - 1) * 10 + 1 AND pr.n * 10, seed_now n, seed_seller s;

INSERT INTO gifts (record_status, name, description, minimum_purchase, valid_from, valid_until, quota, created_by,
  created_at, updated_by, updated_at)
SELECT 0, 'Hadiah ' || i, 'Hadiah nomor ' || i, 100000 * i, n.ns - 86400000000000, n.ns + 30 * 86400000000000::bigint,
  100, s.id, n.ns, s.id, n.ns
FROM generate_series(1, 10) i, seed_now n, seed_seller s;

-- home: banners, content sections, recipes
INSERT INTO banners (record_status, name, description, photo, visible, created_by, created_at, updated_by, updated_at)
SELECT 0, 'Banner ' || i, '', 'banner-default.png', true, s.id, n.ns, s.id, n.ns
FROM generate_series(1, 10) i, seed_now n, seed_seller s;
INSERT INTO contents (record_status, screen, content_type, title, "position", link, visible, created_by, created_at,
  updated_by, updated_at)
SELECT 0, i % 2, 0, 'Bagian ' || i, i, NULL, true, s.id, n.ns, s.id, n.ns
FROM generate_series(1, 10) i, seed_now n, seed_seller s;
INSERT INTO content_items (record_status, content_id, product_id, caption, created_by, created_at, updated_by, updated_at)
SELECT 0, c.id, p.id, '', s.id, n.ns, s.id, n.ns
FROM (SELECT id, row_number() OVER (ORDER BY id) AS n FROM contents WHERE title LIKE 'Bagian %') c
  JOIN seed_products p ON p.n BETWEEN (c.n - 1) * 20 + 1 AND c.n * 20, seed_now n, seed_seller s;

INSERT INTO recipes (record_status, name, photo, description, instagram_link, facebook_link, created_by, created_at,
  updated_by, updated_at)
SELECT 0, 'Resep ' || i, 'recipe-default.png', 'Resep nomor ' || i, '', '', s.id, n.ns, s.id, n.ns
FROM generate_series(1, 200) i, seed_now n, seed_seller s;
CREATE TEMP TABLE seed_recipes AS SELECT id, row_number() OVER (ORDER BY id) AS n FROM recipes WHERE name LIKE 'Resep %';
INSERT INTO recipe_items (record_status, recipe_id, product_id, product_name, product_photo, product_ready_stock,
  product_variant_id, product_variant_stock_unit, quantity, note, created_by, created_at, updated_by, updated_at)
SELECT 0, r.id, v.product_id, v.product_name, v.product_photo, true, v.id, v.stock_unit, 1, '', s.id, n.ns, s.id, n.ns
FROM seed_recipes r, generate_series(0, 4) k, seed_now n, seed_seller s,
  LATERAL (SELECT * FROM seed_variants WHERE seed_variants.n = 1 + (r.n * 61 + k * 2503) % 12500) v;
INSERT INTO recipe_guides (record_status, recipe_id, instruction, created_by, created_at, updated_by, updated_at)
SELECT 0, r.id, 'Langkah ' || k, s.id, n.ns, s.id, n.ns FROM seed_recipes r, generate_series(1, 5) k, seed_now n, seed_seller s;

-- search and personal signals
INSERT INTO search_histories (user_id, keyword, searches, last_searched_at)
SELECT b.id, (ARRAY['bayam', 'ayam', 'wortel', 'tahu', 'tempe'])[1 + k] || ' ' || (b.n % 7), 1 + k, n.ns - k * 3600000000000
FROM seed_buyers b, generate_series(0, 4) k, seed_now n;
INSERT INTO search_misses (keyword, searches, first_searched_at, last_searched_at)
SELECT 'tidak ada ' || i, 1 + i % 20, n.ns, n.ns FROM generate_series(1, 5000) i, seed_now n;
INSERT INTO product_views (user_id, product_id, views, first_viewed_at, last_viewed_at)
SELECT b.id, p.id, 1 + k, n.ns - 86400000000000, n.ns - k * 60000000000
FROM seed_buyers b, generate_series(0, 24) k, seed_now n,
  LATERAL (SELECT id FROM seed_products WHERE seed_products.n = 1 + (b.n * 17 + k * 199) % 5000) p;
INSERT INTO product_purchases (user_id, product_id, purchases, first_purchased_at, last_purchased_at)
SELECT DISTINCT ON (t.user_id, ti.product_id) t.user_id, ti.product_id, 1, t.created_at, t.created_at
FROM transactions t JOIN transaction_items ti ON ti.transaction_id = t.id WHERE t.reference_number LIKE 'LP%';
INSERT INTO product_pairs (product_id, paired_product_id, rank, orders, score)
SELECT p.id, q.id, k, 10 - k, 1.0 / k
FROM seed_products p, generate_series(1, 10) k,
  LATERAL (SELECT id FROM seed_products WHERE seed_products.n = 1 + (p.n + k * 7) % 5000) q;
INSERT INTO product_similarities (product_id, similar_product_id, rank, score)
SELECT p.id, q.id, k, 1.0 / k
FROM seed_products p, generate_series(1, 10) k,
  LATERAL (SELECT id FROM seed_products WHERE seed_products.n = 1 + (p.n + k * 11) % 5000) q;

-- statistics for the dashboard
INSERT INTO daily_statistics (day, new_buyers, ordering_buyers, first_time_buyers, created_orders, completed_orders,
  cancelled_orders, gross_sales, delivery_fees, discounts, revenue, cost_of_goods, delivery_costs, payment_fees,
  gross_profit, net_profit, updated_at)
SELECT current_date - d, 55, 400, 20, 548, 520, 22, 43840000, 5480000, 0, 49320000, 30000000, 5480000, 0, 13840000,
  13840000, n.ns
FROM generate_series(1, 365) d, seed_now n;
INSERT INTO daily_product_sales (day, product_id, product_name, orders, quantity, sales, cost_of_goods)
SELECT current_date - d, p.id, p.name, 3, 6, 60000, 40000
FROM generate_series(1, 365) d JOIN seed_products p ON p.n % 25 = d % 25;
INSERT INTO daily_buyers (day, user_id, first_order)
SELECT DISTINCT ON (to_timestamp(t.created_at / 1e9)::date, t.user_id) to_timestamp(t.created_at / 1e9)::date, t.user_id,
  false
FROM transactions t WHERE t.reference_number LIKE 'LP%';

-- messages (codes and notices) and photos
INSERT INTO messages (user_id, mobile_phone, message_type, body, delivery_status, provider_message_id, channel,
  created_at, updated_at, sent_at)
SELECT b.id, '+6285711' || lpad(b.n::text, 6, '0'), 'otp', 'x', 'delivered', 'wamid.seed' || b.n || '.' || k, 'whatsapp',
  n.ns, n.ns, n.ns
FROM seed_buyers b, generate_series(1, 3) k, seed_now n;
INSERT INTO photos (record_status, filename, mimetype, bytesize, checksum, table_name, table_id, created_by, created_at,
  updated_by, updated_at)
SELECT 0, 'seed-' || p.id || '.webp', 'image/webp', 20000, md5(p.id::text), 'products', p.id, s.id, n.ns, s.id, n.ns
FROM seed_products p, seed_now n, seed_seller s;

ANALYZE;
SELECT relname, n_live_tup FROM pg_stat_user_tables WHERE n_live_tup > 1000 ORDER BY n_live_tup DESC;
