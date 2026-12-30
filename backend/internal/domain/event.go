package domain

import "time"

// Event is a concert. Inventory is tracked separately, per (event, tier).
type Event struct {
	ID            string
	Name          string
	Venue         string
	StartsAt      time.Time
	SalesDeadline time.Time
}

// SalesOpen reports whether bookings are still accepted at the given instant.
// The check is pure; the service feeds it a clock and runs it inside the booking
// transaction so a booking can't slip through on the deadline boundary.
func (e Event) SalesOpen(now time.Time) bool {
	return now.Before(e.SalesDeadline)
}

// TierAvailability is the read-model for the catalog: a tier, its fixed price,
// the event's configured capacity, and how many remain.
type TierAvailability struct {
	Tier       Tier
	PriceCents int64
	Capacity   int
	Available  int
}

// Sold is the number of tickets taken for this tier (capacity - available).
func (a TierAvailability) Sold() int { return a.Capacity - a.Available }
