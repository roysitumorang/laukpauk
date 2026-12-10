-- MariaDB version of seed.sql: two paid transactions for the seller app's action tests.
DELIMITER //
BEGIN NOT ATOMIC
  DECLARE now_ns BIGINT UNSIGNED DEFAULT CAST(UNIX_TIMESTAMP(NOW(6)) * 1000000 AS UNSIGNED) * 1000;
  DECLARE tomorrow_ns BIGINT UNSIGNED DEFAULT now_ns + 86400 * 1000000000;
  DECLARE buyer UUID;
  DECLARE address UUID DEFAULT UUID_v7();
  DECLARE cart1 UUID DEFAULT UUID_v7();
  DECLARE cart2 UUID DEFAULT UUID_v7();
  DECLARE t1 UUID DEFAULT UUID_v7();
  DECLARE t2 UUID DEFAULT UUID_v7();
  DECLARE n INT;

  SELECT id INTO buyer FROM users WHERE username = 'bigben';
  INSERT INTO delivery_addresses (id, record_status, user_id, origin_longitude, origin_latitude, destination_longitude,
    destination_latitude, distance_meters, distance_km, street_address, street_address_note, label, main, created_at, updated_at)
  VALUES (address, 0, buyer, '98.6722', '3.5952', '98.6800', '3.6000', 2500, 3, 'Jl. Merdeka No. 1, Medan', 'Pagar hijau',
    'Rumah', true, now_ns, now_ns);
  INSERT INTO carts (id, created_at, updated_at) VALUES (cart1, now_ns, now_ns), (cart2, now_ns, now_ns);

  INSERT INTO transactions (id, reordered, user_id, cart_id, reference_number, status, sub_status, recipient_name,
    recipient_mobile_phone, buyer_note, shopping_cost, referral_points, voucher_discount, promotion_discount,
    reward_points_discounted, reward_points_discount, wallet_discounted, wallet_amount, wallet_discount,
    discounted_shopping_cost, delivery_estimated_cost, discounted_delivery_estimated_cost, delivery_address_id,
    delivery_destination_latitude, delivery_destination_longitude, delivery_distance_km, delivery_street_address,
    delivery_street_address_note, delivery_instruction, delivery_datetime, payment_amount, paid_at, created_at,
    updated_at, revised_shopping_cost, revised_discounted_shopping_cost, revised_payment_amount, revision_refund,
    delivery_actual_cost)
  VALUES (t1, false, buyer, cart1, 'LP26334001E2E1', 1, 1, 'Budi', '+6281200000001', 'Titip satpam', 15000, 0, 0, 0,
    false, 0, false, 0, 0, 15000, 6000, 6000, address, '3.6000', '98.6800', 3, 'Jl. Merdeka No. 1, Medan',
    'Pagar hijau', 'Telepon dulu', tomorrow_ns, 21000, now_ns, now_ns, now_ns, 15000, 15000, 21000, 0, 6000);

  INSERT INTO transactions (id, reordered, user_id, cart_id, reference_number, status, sub_status, recipient_name,
    recipient_mobile_phone, buyer_note, shopping_cost, referral_points, voucher_discount, promotion_discount,
    reward_points_discounted, reward_points_discount, wallet_discounted, wallet_amount, wallet_discount,
    discounted_shopping_cost, delivery_estimated_cost, discounted_delivery_estimated_cost, delivery_address_id,
    delivery_destination_latitude, delivery_destination_longitude, delivery_distance_km, delivery_street_address,
    delivery_street_address_note, delivery_instruction, delivery_datetime, payment_amount, paid_at,
    withdrawal_requested_at, withdrawal_reason, created_at, updated_at, revised_shopping_cost,
    revised_discounted_shopping_cost, revised_payment_amount, revision_refund, delivery_actual_cost)
  VALUES (t2, false, buyer, cart2, 'LP26334002E2E2', 1, 2, 'Sari', '+6281200000002', '', 5000, 0, 0, 0,
    false, 0, false, 0, 0, 5000, 6000, 6000, address, '3.6000', '98.6800', 3, 'Jl. Merdeka No. 1, Medan', '', '',
    tomorrow_ns, 11000, now_ns, now_ns, 'Salah pesan', now_ns, now_ns, 5000, 5000, 11000, 0, 6000);

  INSERT INTO transaction_items (transaction_id, product_variant_id, product_id, product_name, product_photo, stock_unit,
    base_price, selling_price, discount_minimum_quantity, discount_amount, quantity, subtotal, buyer_note,
    revised_quantity, revised_subtotal, revision_note, out_of_stock)
  SELECT t.id, v.id, v.product_id, p.name, p.photo, v.stock_unit, v.base_price, 5000, 0, 0, t.q, 5000 * t.q, t.note,
    t.q, 5000 * t.q, '', false
  FROM (SELECT id FROM product_variants WHERE record_status = 0 ORDER BY created_at LIMIT 1) first_variant
  JOIN product_variants v ON v.id = first_variant.id
  JOIN products p ON p.id = v.product_id
  CROSS JOIN (SELECT t1 AS id, 3 AS q, 'Yang segar' AS note UNION ALL SELECT t2, 1, '') t;
  SET n = ROW_COUNT();
  IF n = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'no product variant to seed transaction items with';
  END IF;
END //
DELIMITER ;
