package catalog

import (
	"context"

	"github.com/sherpalden/tbs/backend/internal/domain"
	"github.com/sherpalden/tbs/backend/internal/store"
)

// Service is the catalog read path: events and per-event tier availability.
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
