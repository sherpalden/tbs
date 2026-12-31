package booking

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/sherpalden/tbs/backend/internal/domain"
	"github.com/sherpalden/tbs/backend/internal/paging"
	"github.com/sherpalden/tbs/backend/internal/store"
)

// errDuplicateKey is an internal signal that a concurrent request with the same
// idempotency key won the insert race. It never leaves this package.
var errDuplicateKey = errors.New("duplicate idempotency key")

// BookCommand is the validated intent to book, handed to the service by the
// handler. Shape validation (quantities, known tiers, non-empty) has already
// run at the HTTP edge; the service re-asserts invariants via domain.NewBooking.
type BookCommand struct {
	EventID        string
	UserID         string
	Items          []domain.BookingItem
	IdempotencyKey string
}

// Service is the booking write path: it owns the transaction boundary and the
// reserve -> pay -> settle saga.
type Service struct {
	store   *store.Store
	repo    Repository
	payment PaymentGateway
	now     func() time.Time
	newID   func() string
}

// Option customises a Service (used by tests to inject a clock / id generator).
type Option func(*Service)

func WithClock(now func() time.Time) Option  { return func(s *Service) { s.now = now } }
func WithIDGenerator(g func() string) Option { return func(s *Service) { s.newID = g } }

func NewService(s *store.Store, repo Repository, pg PaymentGateway, opts ...Option) *Service {
	svc := &Service{store: s, repo: repo, payment: pg, now: time.Now, newID: randomID}
	for _, o := range opts {
		o(svc)
	}
	return svc
}

// Book places a booking. It runs as a saga because payment is an external call
// that must not happen while a DB transaction (and the inventory row lock) is
// held:
//
//  1. Reserve  (tx):     guarded decrement per tier + persist PENDING booking.
//  2. Pay      (no tx):  charge the gateway, idempotently.
//  3. Settle   (tx):     CONFIRMED, or FAILED + release the held inventory.
//
// A declined payment is a normal outcome: Book returns the FAILED booking and a
// nil error. Non-nil errors are genuine failures (sold out, sales closed, event
// missing, gateway/DB error).
func (s *Service) Book(ctx context.Context, cmd BookCommand) (*domain.Booking, error) {
	if cmd.IdempotencyKey == "" {
		return nil, domain.ErrMissingIdempotencyKey
	}
	now := s.now()

	// Build and validate the order as a domain invariant (defense in depth):
	// known tiers, quantity >= 1, no duplicate tiers, within the per-order cap.
	bk, err := domain.NewBooking(s.newID(), cmd.EventID, cmd.UserID, cmd.Items, now)
	if err != nil {
		return nil, err
	}

	// ---- Phase 1: reserve inventory + persist PENDING, atomically ----
	var replay *domain.Booking
	err = s.store.WithTx(ctx, func(q store.Querier) error {
		// Fast path: this user already produced a booking for this key.
		if existing, err := s.repo.FindByIdempotencyKey(ctx, q, cmd.UserID, cmd.IdempotencyKey); err != nil {
			return err
		} else if existing != nil {
			replay = existing
			return nil
		}

		// Event must exist and still be selling. Checked INSIDE the tx so a
		// booking can't slip past the deadline on the boundary.
		ev, err := s.repo.GetEvent(ctx, q, cmd.EventID)
		if err != nil {
			return err
		}
		if !ev.SalesOpen(now) {
			return domain.ErrSalesClosed
		}

		// Guarded decrement for all tiers in one statement. If any tier is short,
		// Reserve returns false and we roll back the whole tx — all-or-nothing.
		ok, err := s.repo.Reserve(ctx, q, cmd.EventID, bk.Items)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrSoldOut
		}

		// Persist PENDING. If a concurrent request with the SAME key inserted
		// first, the unique index rejects us; roll back (releasing what we just
		// reserved) and treat it as a replay below.
		if err := s.repo.InsertBooking(ctx, q, bk, cmd.IdempotencyKey); err != nil {
			if store.IsUniqueViolation(err) {
				return errDuplicateKey
			}
			return err
		}
		return nil
	})

	switch {
	case errors.Is(err, errDuplicateKey):
		// Lost the race; by now the winner's booking (same user + key) is
		// committed and visible.
		existing, ferr := s.repo.FindByIdempotencyKey(ctx, s.store.Pool, cmd.UserID, cmd.IdempotencyKey)
		if ferr != nil {
			return nil, ferr
		}
		if existing == nil {
			// Shouldn't happen: the unique violation implies a committed row.
			return nil, fmt.Errorf("idempotency conflict but no booking found for key %q", cmd.IdempotencyKey)
		}
		return existing, nil
	case err != nil:
		return nil, err
	}
	if replay != nil {
		// NOTE: a replay of a still-PENDING booking is the saga's in-doubt case
		// (crashed between pay and settle). A reconciler would resolve it; here
		// we return it as-is. See README "Failure modes".
		return replay, nil
	}

	// ---- Phase 2: charge the provider, holding NO transaction ----
	// Doing this inside the reserve tx would pin the inventory row lock for the
	// provider's full latency, serialising every buyer of that tier.
	result, err := s.payment.Charge(ctx, cmd.IdempotencyKey, bk.Total())
	if err != nil {
		// Outcome unknown (e.g. timeout): leave the booking PENDING for
		// reconciliation rather than guessing whether money moved.
		return bk, err
	}

	// ---- Phase 3: settle in a short transaction ----
	if result.Status == domain.PaymentApproved {
		if err := s.store.WithTx(ctx, func(q store.Querier) error {
			return s.repo.Settle(ctx, q, bk.ID, domain.BookingConfirmed, result.Ref, "")
		}); err != nil {
			return nil, err
		}
		bk.Status = domain.BookingConfirmed
		bk.PaymentRef = result.Ref
		return bk, nil
	}

	// Declined: release the reserved inventory and mark FAILED (recording why),
	// atomically.
	if err := s.store.WithTx(ctx, func(q store.Querier) error {
		if err := s.repo.Release(ctx, q, cmd.EventID, bk.Items); err != nil {
			return err
		}
		return s.repo.Settle(ctx, q, bk.ID, domain.BookingFailed, "", result.Reason)
	}); err != nil {
		return nil, err
	}
	bk.Status = domain.BookingFailed
	bk.FailureReason = result.Reason
	return bk, nil
}

// Get returns a booking (with its items) by id.
func (s *Service) Get(ctx context.Context, id string) (*domain.Booking, error) {
	return s.repo.Get(ctx, s.store.Pool, id)
}

// ListByUser returns one page of a user's bookings (newest first), optionally
// filtered by status, after the given cursor. Over-fetches by one to populate
// Page.Next.
func (s *Service) ListByUser(ctx context.Context, userID string, statuses []domain.BookingStatus, limit int, after *paging.Cursor) (paging.Page[domain.Booking], error) {
	rows, err := s.repo.ListByUser(ctx, s.store.Pool, userID, statuses, limit+1, after)
	if err != nil {
		return paging.Page[domain.Booking]{}, err
	}
	return paging.NewPage(rows, limit, func(b domain.Booking) paging.Cursor {
		return paging.Cursor{Time: b.CreatedAt, ID: b.ID}
	}), nil
}

// randomID generates a collision-resistant booking id.
func randomID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return "bk_" + hex.EncodeToString(b[:])
}
