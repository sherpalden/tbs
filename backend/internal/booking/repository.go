package booking

import (
	"context"

	"github.com/sherpalden/tbs/backend/internal/domain"
	"github.com/sherpalden/tbs/backend/internal/store"
)

// Repository is the persistence port for bookings, defined at the consumer.
// Every method takes a store.Querier so the service can compose them inside one
// transaction.
type Repository interface {
	// FindByIdempotencyKey returns a prior booking for the key, or nil.
	FindByIdempotencyKey(ctx context.Context, q store.Querier, key string) (*domain.Booking, error)
	// GetEvent loads an event (for the deadline check). ErrEventNotFound if absent.
	GetEvent(ctx context.Context, q store.Querier, eventID string) (domain.Event, error)
	// Reserve atomically decrements availability for every tier in the order in a
	// single guarded statement, returning false if any tier is short. This is the
	// no-double-booking guard.
	Reserve(ctx context.Context, q store.Querier, eventID string, items []domain.BookingItem) (ok bool, err error)
	// Release gives inventory back for every tier (compensation when payment fails).
	Release(ctx context.Context, q store.Querier, eventID string, items []domain.BookingItem) error
	// InsertBooking persists a PENDING booking and its items. Returns a unique
	// violation (see store.IsUniqueViolation) if the idempotency key is taken.
	InsertBooking(ctx context.Context, q store.Querier, b *domain.Booking, idemKey string) error
	// Settle moves the booking to CONFIRMED (with a payment ref) or FAILED (with
	// a failure reason). The unused field is passed empty.
	Settle(ctx context.Context, q store.Querier, id string, status domain.BookingStatus, paymentRef, failureReason string) error
	// Get loads a booking with its items. ErrBookingNotFound if absent.
	Get(ctx context.Context, q store.Querier, id string) (*domain.Booking, error)
	// ListByUser returns a user's bookings (newest first), optionally filtered to
	// the given statuses (empty = all), each with its items.
	ListByUser(ctx context.Context, q store.Querier, userID string, statuses []domain.BookingStatus) ([]domain.Booking, error)
}

// PostgresRepository implements Repository against Postgres.
type PostgresRepository struct{}

func NewRepository() *PostgresRepository { return &PostgresRepository{} }

func (PostgresRepository) FindByIdempotencyKey(ctx context.Context, q store.Querier, key string) (*domain.Booking, error) {
	var b domain.Booking
	err := q.QueryRow(ctx,
		`SELECT id, event_id, user_id, status, total_cents, COALESCE(payment_ref, ''), COALESCE(failure_reason, ''), created_at
		   FROM bookings
		  WHERE idempotency_key = $1`, key,
	).Scan(&b.ID, &b.EventID, &b.UserID, &b.Status, &b.TotalCents, &b.PaymentRef, &b.FailureReason, &b.CreatedAt)
	if store.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (PostgresRepository) GetEvent(ctx context.Context, q store.Querier, eventID string) (domain.Event, error) {
	var e domain.Event
	err := q.QueryRow(ctx,
		`SELECT id, name, venue, starts_at, sales_deadline
		   FROM events WHERE id = $1`, eventID,
	).Scan(&e.ID, &e.Name, &e.Venue, &e.StartsAt, &e.SalesDeadline)
	if store.IsNotFound(err) {
		return domain.Event{}, domain.ErrEventNotFound
	}
	return e, err
}

// Reserve is the heart of no-double-booking. It decrements availability for
// EVERY tier in the order in a single guarded UPDATE.
//
// The `available >= d.qty` predicate is the per-row guard: a tier that can't be
// satisfied simply doesn't match, so it isn't decremented. Reserve returns false
// when fewer rows matched than items requested (at least one tier was short); the
// caller then rolls back the surrounding transaction, undoing any tiers that did
// decrement — all-or-nothing.
//
// Doing it in ONE statement (not a per-tier loop) also avoids a deadlock:
// Postgres locks the matched rows in one consistent order for every caller, so
// two concurrent bookings with overlapping tiers can't lock them in opposing
// orders. Relies on the order having no duplicate tiers (domain.NewBooking
// guarantees this).
func (PostgresRepository) Reserve(ctx context.Context, q store.Querier, eventID string, items []domain.BookingItem) (bool, error) {
	tiers, qtys := tierQtyArrays(items)
	tag, err := q.Exec(ctx,
		`UPDATE event_inventory ei
		    SET available = ei.available - d.qty
		   FROM unnest($2::text[], $3::int[]) AS d(tier, qty)
		  WHERE ei.event_id = $1
		    AND ei.tier = d.tier
		    AND ei.available >= d.qty`, // the guard: never oversell
		eventID, tiers, qtys)
	if err != nil {
		return false, err
	}
	return int(tag.RowsAffected()) == len(items), nil
}

// Release returns inventory for every tier in the order in one UPDATE
// (compensation when payment is declined).
func (PostgresRepository) Release(ctx context.Context, q store.Querier, eventID string, items []domain.BookingItem) error {
	tiers, qtys := tierQtyArrays(items)
	_, err := q.Exec(ctx,
		`UPDATE event_inventory ei
		    SET available = ei.available + d.qty
		   FROM unnest($2::text[], $3::int[]) AS d(tier, qty)
		  WHERE ei.event_id = $1 AND ei.tier = d.tier`,
		eventID, tiers, qtys)
	return err
}

// InsertBooking persists the PENDING booking and all its items in a SINGLE
// statement (a writable CTE). Being one statement, it is atomic on its own: even
// a caller that passes the pool instead of a transaction cannot leave a booking
// without its items. Returns a unique violation (store.IsUniqueViolation) if the
// idempotency key is already taken.
func (PostgresRepository) InsertBooking(ctx context.Context, q store.Querier, b *domain.Booking, idemKey string) error {
	tiers := make([]string, len(b.Items))
	qtys := make([]int32, len(b.Items))
	prices := make([]int64, len(b.Items))
	for i, it := range b.Items {
		tiers[i] = string(it.Tier)
		qtys[i] = int32(it.Quantity)
		prices[i] = it.Tier.PriceCents()
	}
	_, err := q.Exec(ctx,
		`WITH new_booking AS (
		     INSERT INTO bookings (id, event_id, user_id, status, total_cents, idempotency_key, created_at)
		     VALUES ($1, $2, $3, $4, $5, $6, $7)
		     RETURNING id
		 )
		 INSERT INTO booking_items (booking_id, tier, quantity, unit_price_cents)
		 SELECT nb.id, t.tier, t.qty, t.price
		   FROM new_booking nb, unnest($8::text[], $9::int[], $10::bigint[]) AS t(tier, qty, price)`,
		b.ID, b.EventID, b.UserID, b.Status, b.TotalCents, idemKey, b.CreatedAt,
		tiers, qtys, prices)
	return err
}

// tierQtyArrays splits booking items into parallel arrays for unnest().
func tierQtyArrays(items []domain.BookingItem) ([]string, []int32) {
	tiers := make([]string, len(items))
	qtys := make([]int32, len(items))
	for i, it := range items {
		tiers[i] = string(it.Tier)
		qtys[i] = int32(it.Quantity)
	}
	return tiers, qtys
}

func (PostgresRepository) Settle(ctx context.Context, q store.Querier, id string, status domain.BookingStatus, paymentRef, failureReason string) error {
	_, err := q.Exec(ctx,
		`UPDATE bookings SET status = $2, payment_ref = $3, failure_reason = $4 WHERE id = $1`,
		id, status, paymentRef, failureReason)
	return err
}

func (PostgresRepository) Get(ctx context.Context, q store.Querier, id string) (*domain.Booking, error) {
	var b domain.Booking
	err := q.QueryRow(ctx,
		`SELECT id, event_id, user_id, status, total_cents, COALESCE(payment_ref, ''), COALESCE(failure_reason, ''), created_at
		   FROM bookings WHERE id = $1`, id,
	).Scan(&b.ID, &b.EventID, &b.UserID, &b.Status, &b.TotalCents, &b.PaymentRef, &b.FailureReason, &b.CreatedAt)
	if store.IsNotFound(err) {
		return nil, domain.ErrBookingNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := q.Query(ctx,
		`SELECT tier, quantity FROM booking_items WHERE booking_id = $1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var it domain.BookingItem
		var tier string
		if err := rows.Scan(&tier, &it.Quantity); err != nil {
			return nil, err
		}
		it.Tier = domain.Tier(tier)
		b.Items = append(b.Items, it)
	}
	return &b, rows.Err()
}

func (PostgresRepository) ListByUser(ctx context.Context, q store.Querier, userID string, statuses []domain.BookingStatus) ([]domain.Booking, error) {
	// Build the query: always filter by user; optionally by status.
	sql := `SELECT id, event_id, user_id, status, total_cents, COALESCE(payment_ref, ''), COALESCE(failure_reason, ''), created_at
	          FROM bookings
	         WHERE user_id = $1`
	args := []any{userID}
	if len(statuses) > 0 {
		ss := make([]string, len(statuses))
		for i, s := range statuses {
			ss[i] = string(s)
		}
		sql += ` AND status = ANY($2)`
		args = append(args, ss)
	}
	sql += ` ORDER BY created_at DESC`

	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byID := make(map[string]*domain.Booking)
	order := make([]string, 0)
	for rows.Next() {
		var b domain.Booking
		if err := rows.Scan(&b.ID, &b.EventID, &b.UserID, &b.Status, &b.TotalCents, &b.PaymentRef, &b.FailureReason, &b.CreatedAt); err != nil {
			return nil, err
		}
		stored := b
		byID[b.ID] = &stored
		order = append(order, b.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(order) == 0 {
		return []domain.Booking{}, nil
	}

	// Load all items in a single query (no N+1), then stitch them in.
	irows, err := q.Query(ctx,
		`SELECT booking_id, tier, quantity FROM booking_items WHERE booking_id = ANY($1)`, order)
	if err != nil {
		return nil, err
	}
	defer irows.Close()
	for irows.Next() {
		var bookingID, tier string
		var quantity int
		if err := irows.Scan(&bookingID, &tier, &quantity); err != nil {
			return nil, err
		}
		if bk := byID[bookingID]; bk != nil {
			bk.Items = append(bk.Items, domain.BookingItem{Tier: domain.Tier(tier), Quantity: quantity})
		}
	}
	if err := irows.Err(); err != nil {
		return nil, err
	}

	out := make([]domain.Booking, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	return out, nil
}
