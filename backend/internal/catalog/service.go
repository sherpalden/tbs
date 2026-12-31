package catalog

import (
	"context"

	"github.com/sherpalden/tbs/backend/internal/domain"
	"github.com/sherpalden/tbs/backend/internal/paging"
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

// ListEvents returns one page of events (ascending by start time) after the
// given cursor. Over-fetches by one to populate Page.Next.
func (s *Service) ListEvents(ctx context.Context, limit int, after *paging.Cursor) (paging.Page[domain.Event], error) {
	rows, err := s.repo.ListEvents(ctx, s.store.Pool, limit+1, after)
	if err != nil {
		return paging.Page[domain.Event]{}, err
	}
	return paging.NewPage(rows, limit, func(e domain.Event) paging.Cursor {
		return paging.Cursor{Time: e.StartsAt, ID: e.ID}
	}), nil
}

// EventTiers returns the fixed tier catalog joined with this event's live
// availability. Returns domain.ErrEventNotFound if the event is unknown.
func (s *Service) EventTiers(ctx context.Context, eventID string) ([]domain.TierAvailability, error) {
	if _, err := s.repo.GetEvent(ctx, s.store.Pool, eventID); err != nil {
		return nil, err
	}
	return s.repo.TierAvailability(ctx, s.store.Pool, eventID)
}
