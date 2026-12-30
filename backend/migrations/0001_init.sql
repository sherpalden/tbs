-- Schema for the ticket booking system.
-- The consistency guarantees that prevent double-booking live HERE, at the
-- store, as constraints — the application leans on them rather than re-checking
-- in Go.

CREATE TABLE events (
    id             TEXT PRIMARY KEY,
    name           TEXT        NOT NULL,
    venue          TEXT        NOT NULL,
    starts_at      TIMESTAMPTZ NOT NULL,
    sales_deadline TIMESTAMPTZ NOT NULL
);

-- One row per (event, tier).
--   capacity  = the configured total for this tier (set at provisioning, static).
--   available = the live guarded counter that bookings decrement.
-- sold is derived as capacity - available.
--
-- The CHECKs are hard backstops: even if application logic were buggy, the
-- database refuses to oversell (available < 0) or exceed capacity.
CREATE TABLE event_inventory (
    event_id  TEXT    NOT NULL REFERENCES events (id),
    tier      TEXT    NOT NULL,
    capacity  INTEGER NOT NULL CHECK (capacity >= 0),
    available INTEGER NOT NULL CHECK (available >= 0 AND available <= capacity),
    PRIMARY KEY (event_id, tier)
);

-- user_id is a mocked identity (no auth / user management in scope). It's the
-- client-supplied principal a booking is attributed to, so the "two users
-- booking the same ticket" scenario is representable.
CREATE TABLE bookings (
    id              TEXT PRIMARY KEY,
    event_id        TEXT        NOT NULL REFERENCES events (id),
    user_id         TEXT        NOT NULL,
    status          TEXT        NOT NULL CHECK (status IN ('PENDING', 'CONFIRMED', 'FAILED')),
    total_cents     BIGINT      NOT NULL CHECK (total_cents >= 0),
    payment_ref     TEXT,       -- set when CONFIRMED (provider charge reference)
    failure_reason  TEXT,       -- set when FAILED (why the payment was declined)
    idempotency_key TEXT        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Browse a user's bookings.
CREATE INDEX bookings_user_id ON bookings (user_id);

-- Makes bookings idempotent: a retried request with the same key cannot create a
-- second booking. Concurrent inserts race here and exactly one wins; the loser
-- is turned into a safe replay in the repository.
CREATE UNIQUE INDEX bookings_idempotency_key ON bookings (idempotency_key);

CREATE TABLE booking_items (
    booking_id       TEXT    NOT NULL REFERENCES bookings (id),
    tier             TEXT    NOT NULL,
    quantity         INTEGER NOT NULL CHECK (quantity >= 1),
    unit_price_cents BIGINT  NOT NULL,
    PRIMARY KEY (booking_id, tier)
);
