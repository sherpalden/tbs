-- Seed data: a couple of events, each with the three tiers and a future sales
-- deadline. Re-running is safe (ON CONFLICT DO NOTHING), though the migration
-- runner already applies each file at most once.

INSERT INTO events (id, name, venue, starts_at, sales_deadline) VALUES
    ('evt_aurora',   'Aurora Live',     'Kathmandu Arena',  now() + interval '30 days', now() + interval '29 days'),
    ('evt_midnight', 'Midnight Echoes', 'Pokhara Grounds',  now() + interval '60 days', now() + interval '59 days')
ON CONFLICT (id) DO NOTHING;

-- available starts equal to capacity (nothing sold yet).
INSERT INTO event_inventory (event_id, tier, capacity, available) VALUES
    ('evt_aurora',   'VIP',       100,  100),
    ('evt_aurora',   'FRONT_ROW', 200,  200),
    ('evt_aurora',   'GA',        1000, 1000),
    ('evt_midnight', 'VIP',       50,   50),
    ('evt_midnight', 'FRONT_ROW', 150,  150),
    ('evt_midnight', 'GA',        800,  800)
ON CONFLICT (event_id, tier) DO NOTHING;
