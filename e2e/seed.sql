-- Two paid transactions for the seller app's action tests: one to process, ship and complete, and one whose buyer
-- asked to cancel. They reuse the seed seller as the buyer and the variants the UI test created.
\set ON_ERROR_STOP on
DO $$
DECLARE
  now_ns bigint := (extract(epoch FROM clock_timestamp()) * 1e9)::bigint;
  tomorrow_ns bigint := now_ns + 86400::bigint * 1000000000;
  buyer uuid;
  address uuid;
  cart1 uuid;
  cart2 uuid;
  t1 uuid;
  t2 uuid;
  v record;
  n int := 0;
BEGIN
  SELECT id INTO buyer FROM users WHERE username = 'bigben';
  INSERT INTO delivery_addresses (record_status, user_id, origin_longitude, origin_latitude, destination_longitude,
    destination_latitude, distance_meters, distance_km, street_address, street_address_note, label, main, created_at, updated_at)
  VALUES (0, buyer, '98.6722', '3.5952', '98.6800', '3.6000', 2500, 3, 'Jl. Merdeka No. 1, Medan', 'Pagar hijau',
    'Rumah', true, now_ns, now_ns)
  RETURNING id INTO address;
  INSERT INTO carts (created_at, updated_at) VALUES (now_ns, now_ns) RETURNING id INTO cart1;
  INSERT INTO carts (created_at, updated_at) VALUES (now_ns, now_ns) RETURNING id INTO cart2;

  INSERT INTO transactions (reordered, user_id, cart_id, reference_number, status, sub_status, recipient_name,
    recipient_mobile_phone, buyer_note, shopping_cost, referrer_points, referee_points, voucher_discount, promotion_discount,
    points_discounted, points_discount, wallet_discounted, wallet_amount, wallet_discount,
    discounted_shopping_cost, delivery_estimated_cost, discounted_delivery_estimated_cost, delivery_address_id,
    delivery_destination_latitude, delivery_destination_longitude, delivery_distance_km, delivery_street_address,
    delivery_street_address_note, delivery_instruction, delivery_datetime, payment_amount, paid_at, created_at,
    updated_at, revised_shopping_cost, revised_discounted_shopping_cost, revised_payment_amount, revision_refund, cancellation_refund, points_refund,
    delivery_actual_cost)
  VALUES (false, buyer, cart1, 'LP26334001E2E1', 1, 1, 'Budi', '+6281200000001', 'Titip satpam', 15000, 0, 0, 0, 0,
    false, 0, false, 0, 0, 15000, 6000, 6000, address, '3.6000', '98.6800', 3, 'Jl. Merdeka No. 1, Medan',
    'Pagar hijau', 'Telepon dulu', tomorrow_ns, 21000, now_ns, now_ns, now_ns, 15000, 15000, 21000, 0, 0, 0, 6000)
  RETURNING id INTO t1;

  INSERT INTO transactions (reordered, user_id, cart_id, reference_number, status, sub_status, recipient_name,
    recipient_mobile_phone, buyer_note, shopping_cost, referrer_points, referee_points, voucher_discount, promotion_discount,
    points_discounted, points_discount, wallet_discounted, wallet_amount, wallet_discount,
    discounted_shopping_cost, delivery_estimated_cost, discounted_delivery_estimated_cost, delivery_address_id,
    delivery_destination_latitude, delivery_destination_longitude, delivery_distance_km, delivery_street_address,
    delivery_street_address_note, delivery_instruction, delivery_datetime, payment_amount, paid_at,
    cancellation_requested_at, cancellation_reason, created_at, updated_at, revised_shopping_cost,
    revised_discounted_shopping_cost, revised_payment_amount, revision_refund, cancellation_refund, points_refund, delivery_actual_cost)
  VALUES (false, buyer, cart2, 'LP26334002E2E2', 1, 2, 'Sari', '+6281200000002', '', 5000, 0, 0, 0, 0,
    false, 0, false, 0, 0, 5000, 6000, 6000, address, '3.6000', '98.6800', 3, 'Jl. Merdeka No. 1, Medan', '', '',
    tomorrow_ns, 11000, now_ns, now_ns, 'Salah pesan', now_ns, now_ns, 5000, 5000, 11000, 0, 0, 0, 6000)
  RETURNING id INTO t2;

  FOR v IN SELECT pv.id, pv.product_id, p.name, p.photo, pv.stock_unit, pv.base_price, pv.selling_price
           FROM product_variants pv JOIN products p ON p.id = pv.product_id
           WHERE pv.record_status = 0 ORDER BY pv.created_at LIMIT 1 LOOP
    n := n + 1;
    INSERT INTO transaction_items (transaction_id, product_variant_id, product_id, product_name, product_photo, stock_unit,
      base_price, selling_price, discount_minimum_quantity, discount_amount, quantity, subtotal, buyer_note,
      revised_quantity, revised_subtotal, revision_note, out_of_stock)
    VALUES (t1, v.id, v.product_id, v.name, v.photo, v.stock_unit, v.base_price, 5000, 0, 0, 3, 15000, 'Yang segar',
      3, 15000, '', false),
           (t2, v.id, v.product_id, v.name, v.photo, v.stock_unit, v.base_price, 5000, 0, 0, 1, 5000, '',
      1, 5000, '', false);
  END LOOP;
  IF n = 0 THEN
    RAISE EXCEPTION 'no product variant to seed transaction items with';
  END IF;
END $$;
