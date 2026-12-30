package domain

import "fmt"

// Tier is a ticket class. The set of tiers and their prices are a fixed, global
// catalog: every event offers the same tiers at the same prices. domain is the
// single source of truth for what a valid tier is — other layers delegate here
// (e.g. request validation calls ParseTier) rather than hardcoding the list.
type Tier string

const (
	TierVIP      Tier = "VIP"
	TierFrontRow Tier = "FRONT_ROW"
	TierGA       Tier = "GA"
)

// prices are held in cents to avoid floating-point money.
var tierPriceCents = map[Tier]int64{
	TierVIP:      10000, // $100
	TierFrontRow: 5000,  // $50
	TierGA:       1000,  // $10
}

// AllTiers returns the tiers in display order.
func AllTiers() []Tier { return []Tier{TierVIP, TierFrontRow, TierGA} }

// ParseTier validates a raw string against the known tier set.
func ParseTier(s string) (Tier, error) {
	t := Tier(s)
	if _, ok := tierPriceCents[t]; !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownTier, s)
	}
	return t, nil
}

// PriceCents returns the unit price for the tier.
func (t Tier) PriceCents() int64 { return tierPriceCents[t] }
