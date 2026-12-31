package booking_test

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sherpalden/tbs/backend/internal/booking"
	"github.com/sherpalden/tbs/backend/internal/domain"
	"github.com/sherpalden/tbs/backend/internal/payment"
	"github.com/sherpalden/tbs/backend/internal/store"
)

// These tests exercise the real no-double-booking and idempotency guarantees,
// which live in Postgres (row locks + the guarded decrement) and cannot be
// unit-tested with a mock. They need a real database:
//
//	TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/tbs?sslmode=disable" go test ./...
//
// Without that env var they skip, so `go test ./...` stays green on a machine
// with no database.

func testStore(t *testing.T) *store.Store {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run the DB-backed integration tests")
	}
	st, err := store.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	t.Cleanup(st.Close)
	if err := store.Migrate(context.Background(), st); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return st
}

// seedEvent inserts a throwaway event with a single VIP tier of the given
// capacity and returns its id. A unique id per run keeps tests isolated.
func seedEvent(t *testing.T, st *store.Store, vipCapacity int) string {
	t.Helper()
	ctx := context.Background()
	id := fmt.Sprintf("evt_test_%d", time.Now().UnixNano())
	if _, err := st.Pool.Exec(ctx,
		`INSERT INTO events (id, name, venue, starts_at, sales_deadline)
		 VALUES ($1, 'Test Event', 'Test Venue', now() + interval '10 days', now() + interval '9 days')`,
		id); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := st.Pool.Exec(ctx,
		`INSERT INTO event_inventory (event_id, tier, capacity, available) VALUES ($1, 'VIP', $2, $2)`,
		id, vipCapacity); err != nil {
		t.Fatalf("seed inventory: %v", err)
	}
	return id
}

func vipAvailable(t *testing.T, st *store.Store, eventID string) int {
	t.Helper()
	var available int
	if err := st.Pool.QueryRow(context.Background(),
		`SELECT available FROM event_inventory WHERE event_id = $1 AND tier = 'VIP'`, eventID,
	).Scan(&available); err != nil {
		t.Fatalf("read availability: %v", err)
	}
	return available
}

// TestConcurrentBookings_NeverOversell fires far more concurrent bookings than
// there is capacity and asserts exactly capacity succeed and availability lands
// at zero (never negative).
func TestConcurrentBookings_NeverOversell(t *testing.T) {
	st := testStore(t)
	const capacity = 20
	eventID := seedEvent(t, st, capacity)
	svc := booking.NewService(st, booking.NewRepository(), payment.NewMock(0))

	const attempts = 60
	var confirmed int64
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			bk, err := svc.Book(context.Background(), booking.BookCommand{
				EventID:        eventID,
				UserID:         fmt.Sprintf("user-%d", i),
				Items:          []domain.BookingItem{{Tier: domain.TierVIP, Quantity: 1}},
				IdempotencyKey: fmt.Sprintf("key-%d", i),
			})
			if err == nil && bk.Status == domain.BookingConfirmed {
				atomic.AddInt64(&confirmed, 1)
			}
		}(i)
	}
	wg.Wait()

	if confirmed != capacity {
		t.Errorf("confirmed bookings = %d, want %d", confirmed, capacity)
	}
	if got := vipAvailable(t, st, eventID); got != 0 {
		t.Errorf("available = %d, want 0 (never oversold)", got)
	}
}

// TestConcurrentSameKey_ExactlyOnce fires many concurrent requests with the same
// user and idempotency key and asserts exactly one booking is created and
// inventory is decremented exactly once.
func TestConcurrentSameKey_ExactlyOnce(t *testing.T) {
	st := testStore(t)
	const capacity = 10
	eventID := seedEvent(t, st, capacity)
	svc := booking.NewService(st, booking.NewRepository(), payment.NewMock(0))

	const attempts = 20
	ids := make([]string, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			bk, err := svc.Book(context.Background(), booking.BookCommand{
				EventID:        eventID,
				UserID:         "same-user",
				Items:          []domain.BookingItem{{Tier: domain.TierVIP, Quantity: 1}},
				IdempotencyKey: "same-key",
			})
			if err == nil && bk != nil {
				ids[i] = bk.ID
			}
		}(i)
	}
	wg.Wait()

	unique := make(map[string]struct{})
	for _, id := range ids {
		if id != "" {
			unique[id] = struct{}{}
		}
	}
	if len(unique) != 1 {
		t.Errorf("distinct bookings = %d, want 1 (idempotent)", len(unique))
	}
	if got := vipAvailable(t, st, eventID); got != capacity-1 {
		t.Errorf("available = %d, want %d (decremented exactly once)", got, capacity-1)
	}
}
