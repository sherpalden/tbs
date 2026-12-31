-- Larger demo dataset for exercising pagination: 30 generated events and a
-- sample user (user-demo) with 30 bookings. Runs after the two named demo events
-- from 0002, so the catalog holds 32 events in total.

-- 30 events, each starting a few days apart so the (starts_at, id) keyset order
-- is well-defined.
INSERT INTO events (id, name, venue, starts_at, sales_deadline)
SELECT 'evt_' || lpad(g::text, 3, '0'),
       'Concert #' || g,
       (ARRAY['Kathmandu Arena', 'Pokhara Grounds', 'Lalitpur Hall',
              'Bhaktapur Square', 'Chitwan Dome'])[1 + (g % 5)],
       now() + ((g * 2) || ' days')::interval,
       now() + ((g * 2 - 1) || ' days')::interval
FROM generate_series(1, 30) AS g
ON CONFLICT (id) DO NOTHING;

-- The same three tiers for every generated event.
INSERT INTO event_inventory (event_id, tier, capacity, available)
SELECT 'evt_' || lpad(g::text, 3, '0'), t.tier, t.cap, t.cap
FROM generate_series(1, 30) AS g
CROSS JOIN (VALUES ('VIP', 100), ('FRONT_ROW', 200), ('GA', 1000)) AS t(tier, cap)
ON CONFLICT (event_id, tier) DO NOTHING;

-- user-demo: 30 confirmed bookings, one GA ticket each, spread across the events
-- and staggered in time so the newest-first booking list paginates cleanly.
INSERT INTO bookings (id, event_id, user_id, status, total_cents, payment_ref, idempotency_key, created_at)
SELECT 'bk_seed_' || lpad(g::text, 3, '0'),
       'evt_' || lpad((1 + (g % 30))::text, 3, '0'),
       'user-demo',
       'CONFIRMED',
       1000,
       'mock_seed_' || g,
       'seed-' || g,
       now() - (g || ' hours')::interval
FROM generate_series(1, 30) AS g
ON CONFLICT (user_id, idempotency_key) DO NOTHING;

INSERT INTO booking_items (booking_id, tier, quantity, unit_price_cents)
SELECT 'bk_seed_' || lpad(g::text, 3, '0'), 'GA', 1, 1000
FROM generate_series(1, 30) AS g
ON CONFLICT (booking_id, tier) DO NOTHING;

-- Keep inventory consistent with those seeded bookings (one GA sold per event).
UPDATE event_inventory ei
SET available = ei.available - 1
FROM generate_series(1, 30) AS g
WHERE ei.event_id = 'evt_' || lpad((1 + (g % 30))::text, 3, '0')
  AND ei.tier = 'GA';
