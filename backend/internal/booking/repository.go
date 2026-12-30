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
	// Reserve atomically decrements availability for one tier, returning false
	// if there isn't enough. This is the no-double-booking guard.
	Reserve(ctx context.Context, q store.Querier, eventID string, tier domain.Tier, qty int) (ok bool, err error)
	// Release gives inventory back (compensation when payment fails).
	Release(ctx context.Context, q store.Querier, eventID string, tier domain.Tier, qty int) error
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

// Reserve is the heart of no-double-booking.
//
// The guarded atomic decrement does the check and the write in one statement:
// the `available >= $3` predicate means a request that can't be fully satisfied
// matches zero rows and changes nothing. The UPDATE also takes a row lock on the
// (event, tier) row, so concurrent reservations of the same tier are serialized
// by Postgres — no read-then-write race, no overselling.
func (PostgresRepository) Reserve(ctx context.Context, q store.Querier, eventID string, tier domain.Tier, qty int) (bool, error) {
	tag, err := q.Exec(ctx,
		`UPDATE event_inventory
		    SET available = available - $3
		  WHERE event_id = $1
		    AND tier = $2
		    AND available >= $3`, // the guard: never oversell
		eventID, string(tier), qty)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (PostgresRepository) Release(ctx context.Context, q store.Querier, eventID string, tier domain.Tier, qty int) error {
	_, err := q.Exec(ctx,
		`UPDATE event_inventory
		    SET available = available + $3
		  WHERE event_id = $1 AND tier = $2`,
		eventID, string(tier), qty)
	return err
}

func (PostgresRepository) InsertBooking(ctx context.Context, q store.Querier, b *domain.Booking, idemKey string) error {
	if _, err := q.Exec(ctx,
		`INSERT INTO bookings (id, event_id, user_id, status, total_cents, idempotency_key, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		b.ID, b.EventID, b.UserID, b.Status, b.TotalCents, idemKey, b.CreatedAt,
	); err != nil {
		return err
	}
	for _, it := range b.Items {
		if _, err := q.Exec(ctx,
			`INSERT INTO booking_items (booking_id, tier, quantity, unit_price_cents)
			 VALUES ($1, $2, $3, $4)`,
			b.ID, string(it.Tier), it.Quantity, it.Tier.PriceCents(),
		); err != nil {
			return err
		}
	}
	return nil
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
