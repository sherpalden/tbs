package catalog

import (
	"context"
	"time"

	"github.com/sherpalden/tbs/backend/internal/domain"
	"github.com/sherpalden/tbs/backend/internal/paging"
	"github.com/sherpalden/tbs/backend/internal/store"
)

// Repository is the persistence contract for the catalog. Methods take a
// store.Querier so they run on the pool or inside a transaction.
type Repository interface {
	// Events ordered by (starts_at, id); at most limit rows after the cursor.
	ListEvents(ctx context.Context, q store.Querier, limit int, after *paging.Cursor) ([]domain.Event, error)
	GetEvent(ctx context.Context, q store.Querier, eventID string) (domain.Event, error)
	TierAvailability(ctx context.Context, q store.Querier, eventID string) ([]domain.TierAvailability, error)
}

// PostgresRepository implements Repository against Postgres.
type PostgresRepository struct{}

func NewRepository() *PostgresRepository { return &PostgresRepository{} }

func (PostgresRepository) ListEvents(ctx context.Context, q store.Querier, limit int, after *paging.Cursor) ([]domain.Event, error) {
	var afterTime *time.Time
	var afterID string
	if after != nil {
		afterTime = &after.Time
		afterID = after.ID
	}
	// Keyset pagination: ($2 IS NULL) selects the first page; otherwise take rows
	// strictly after the (starts_at, id) cursor. The id tiebreaker makes the
	// order total even when two events share a start time.
	rows, err := q.Query(ctx,
		`SELECT id, name, venue, starts_at, sales_deadline
		   FROM events
		  WHERE ($2::timestamptz IS NULL OR (starts_at, id) > ($2, $3))
		  ORDER BY starts_at, id
		  LIMIT $1`,
		limit, afterTime, afterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Venue, &e.StartsAt, &e.SalesDeadline); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (PostgresRepository) GetEvent(ctx context.Context, q store.Querier, eventID string) (domain.Event, error) {
	var e domain.Event
	err := q.QueryRow(ctx,
		`SELECT id, name, venue, starts_at, sales_deadline
		   FROM events
		  WHERE id = $1`, eventID,
	).Scan(&e.ID, &e.Name, &e.Venue, &e.StartsAt, &e.SalesDeadline)
	if store.IsNotFound(err) {
		return domain.Event{}, domain.ErrEventNotFound
	}
	return e, err
}

func (PostgresRepository) TierAvailability(ctx context.Context, q store.Querier, eventID string) ([]domain.TierAvailability, error) {
	rows, err := q.Query(ctx,
		`SELECT tier, capacity, available
		   FROM event_inventory
		  WHERE event_id = $1`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Index DB rows by tier so we can emit tiers in the canonical catalog order
	// with their fixed prices from the domain.
	type counts struct{ capacity, available int }
	byTier := make(map[domain.Tier]counts)
	for rows.Next() {
		var tier string
		var c counts
		if err := rows.Scan(&tier, &c.capacity, &c.available); err != nil {
			return nil, err
		}
		byTier[domain.Tier(tier)] = c
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]domain.TierAvailability, 0, len(domain.AllTiers()))
	for _, t := range domain.AllTiers() {
		c := byTier[t]
		out = append(out, domain.TierAvailability{
			Tier:       t,
			PriceCents: t.PriceCents(),
			Capacity:   c.capacity,
			Available:  c.available,
		})
	}
	return out, nil
}
