package catalog

import (
	"context"

	"github.com/sherpalden/tbs/backend/internal/domain"
	"github.com/sherpalden/tbs/backend/internal/store"
)

// Repository is defined here, at the consumer, so the service depends on an
// interface it owns ("accept interfaces, return structs"). The concrete
// Postgres implementation lives in repository.go.
type Repository interface {
	ListEvents(ctx context.Context, q store.Querier) ([]domain.Event, error)
	GetEvent(ctx context.Context, q store.Querier, eventID string) (domain.Event, error)
	TierAvailability(ctx context.Context, q store.Querier, eventID string) ([]domain.TierAvailability, error)
}

// Service is the read path: events and per-event availability. It's read-only
// and tolerant of brief staleness, which is what makes it cache- and
// replica-friendly at scale (see README).
type Service struct {
	store *store.Store
	repo  Repository
}

func NewService(s *store.Store, repo Repository) *Service {
	return &Service{store: s, repo: repo}
}

// ListEvents returns all events.
func (s *Service) ListEvents(ctx context.Context) ([]domain.Event, error) {
	// Reads run directly on the pool (no transaction needed).
	return s.repo.ListEvents(ctx, s.store.Pool)
}

// EventTiers returns the fixed tier catalog joined with this event's live
// availability. Returns domain.ErrEventNotFound if the event is unknown.
func (s *Service) EventTiers(ctx context.Context, eventID string) ([]domain.TierAvailability, error) {
	if _, err := s.repo.GetEvent(ctx, s.store.Pool, eventID); err != nil {
		return nil, err
	}
	return s.repo.TierAvailability(ctx, s.store.Pool, eventID)
}
