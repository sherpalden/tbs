package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewBooking_Invariants(t *testing.T) {
	valid := []BookingItem{{Tier: TierVIP, Quantity: 2}, {Tier: TierGA, Quantity: 4}}

	tests := []struct {
		name    string
		user    string
		items   []BookingItem
		wantErr error
	}{
		{"valid order", "u1", valid, nil},
		{"missing user", "", valid, ErrMissingUser},
		{"no items", "u1", nil, ErrNoItems},
		{"quantity below one", "u1", []BookingItem{{Tier: TierVIP, Quantity: 0}}, ErrInvalidQuantity},
		{"unknown tier", "u1", []BookingItem{{Tier: "BALCONY", Quantity: 1}}, ErrUnknownTier},
		{"duplicate tier", "u1", []BookingItem{{Tier: TierVIP, Quantity: 1}, {Tier: TierVIP, Quantity: 1}}, ErrDuplicateTier},
		{"over per-order cap", "u1", []BookingItem{{Tier: TierVIP, Quantity: MaxTicketsPerOrder + 1}}, ErrTooManyTickets},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBooking("bk_1", "evt_1", tt.user, tt.items, time.Now())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewBooking error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewBooking_TotalsAndStatus(t *testing.T) {
	// 2 x VIP ($100) + 4 x GA ($10) = $240 = 24000 cents.
	items := []BookingItem{{Tier: TierVIP, Quantity: 2}, {Tier: TierGA, Quantity: 4}}
	bk, err := NewBooking("bk_1", "evt_1", "u1", items, time.Now())
	if err != nil {
		t.Fatalf("NewBooking: %v", err)
	}
	if bk.TotalCents != 24000 {
		t.Errorf("TotalCents = %d, want 24000", bk.TotalCents)
	}
	if bk.Total() != (Money{Cents: 24000, Currency: "USD"}) {
		t.Errorf("Total() = %v, want 24000 USD", bk.Total())
	}
	if bk.Status != BookingPending {
		t.Errorf("Status = %s, want %s", bk.Status, BookingPending)
	}
}

func TestParseTier(t *testing.T) {
	for _, tier := range AllTiers() {
		if _, err := ParseTier(string(tier)); err != nil {
			t.Errorf("ParseTier(%q) unexpected error: %v", tier, err)
		}
	}
	if _, err := ParseTier("nope"); !errors.Is(err, ErrUnknownTier) {
		t.Errorf("ParseTier(nope) error = %v, want ErrUnknownTier", err)
	}
}

func TestTierAvailability_Sold(t *testing.T) {
	a := TierAvailability{Capacity: 100, Available: 30}
	if got := a.Sold(); got != 70 {
		t.Errorf("Sold() = %d, want 70", got)
	}
}

func TestEvent_SalesOpen(t *testing.T) {
	now := time.Now()
	if !(Event{SalesDeadline: now.Add(time.Hour)}).SalesOpen(now) {
		t.Error("event before deadline should be open")
	}
	if (Event{SalesDeadline: now.Add(-time.Hour)}).SalesOpen(now) {
		t.Error("event past deadline should be closed")
	}
}
