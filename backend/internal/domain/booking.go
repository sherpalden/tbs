package domain

import "time"

// BookingStatus tracks the saga state of a booking.
//
//	PENDING   -> inventory reserved, payment not yet settled
//	CONFIRMED -> payment approved
//	FAILED    -> payment declined (reserved inventory was released)
type BookingStatus string

const (
	BookingPending   BookingStatus = "PENDING"
	BookingConfirmed BookingStatus = "CONFIRMED"
	BookingFailed    BookingStatus = "FAILED"
)

// BookingItem is one tier line within a booking: "2x VIP".
type BookingItem struct {
	Tier     Tier
	Quantity int
}

// Validate enforces the per-item invariant. This is re-checked in the domain
// (not only at the HTTP edge) because the service must protect its invariants
// regardless of who calls it — a test, a CLI, or a queue consumer.
func (i BookingItem) Validate() error {
	if _, err := ParseTier(string(i.Tier)); err != nil {
		return err
	}
	if i.Quantity < 1 {
		return ErrInvalidQuantity
	}
	return nil
}

// SubtotalCents is the line total: unit price x quantity.
func (i BookingItem) SubtotalCents() int64 {
	return i.Tier.PriceCents() * int64(i.Quantity)
}

// Booking is a purchase of one or more tier lines for a single event, attributed
// to a (mocked) user.
type Booking struct {
	ID            string
	EventID       string
	UserID        string
	Items         []BookingItem
	Status        BookingStatus
	TotalCents    int64
	PaymentRef    string
	FailureReason string // set when Status is FAILED
	CreatedAt     time.Time
}

// NewBooking constructs a PENDING booking after validating the whole order as an
// invariant: non-empty, known tiers, quantities >= 1, no duplicate tiers, and
// within the per-order cap. Returns a domain error on any violation.
func NewBooking(id, eventID, userID string, items []BookingItem, now time.Time) (*Booking, error) {
	if userID == "" {
		return nil, ErrMissingUser
	}
	if len(items) == 0 {
		return nil, ErrNoItems
	}
	seen := make(map[Tier]bool, len(items))
	var total, count int64
	for _, it := range items {
		if err := it.Validate(); err != nil {
			return nil, err
		}
		if seen[it.Tier] {
			return nil, ErrDuplicateTier
		}
		seen[it.Tier] = true
		total += it.SubtotalCents()
		count += int64(it.Quantity)
	}
	if count > MaxTicketsPerOrder {
		return nil, ErrTooManyTickets
	}
	return &Booking{
		ID:         id,
		EventID:    eventID,
		UserID:     userID,
		Items:      items,
		Status:     BookingPending,
		TotalCents: total,
		CreatedAt:  now,
	}, nil
}

// Total returns the order amount as Money.
func (b Booking) Total() Money { return USD(b.TotalCents) }
