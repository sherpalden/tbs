// Package payment provides payment-gateway adapters. It implements the
// booking.PaymentGateway port without importing the booking package — the two
// meet only through domain types, so the dependency points inward (payment ->
// domain), never sideways.
package payment

import (
	"context"
	"fmt"

	"github.com/sherpalden/tbs/backend/internal/domain"
)

// MockGateway simulates a payment provider. It's deterministic so demos and
// tests are reproducible: a charge is declined only if declineOver is set and
// the amount exceeds it; otherwise it's approved.
//
// A real adapter (Stripe, etc.) would drop in here with the same Charge
// signature and be injected at main — the booking service wouldn't change.
type MockGateway struct {
	// declineOver, when > 0, declines charges strictly above this many cents.
	declineOver int64
}

// NewMock returns a gateway that declines charges above declineOver cents (0
// approves everything). Configurable so the decline/compensation path is
// demonstrable.
func NewMock(declineOver int64) *MockGateway { return &MockGateway{declineOver: declineOver} }

// Charge is idempotent on idemKey: the returned reference is derived from the
// key, so replaying the same booking yields the same charge reference rather
// than a second charge — mirroring how real providers behave.
func (m *MockGateway) Charge(ctx context.Context, idemKey string, amount domain.Money) (domain.ChargeResult, error) {
	if m.declineOver > 0 && amount.Cents > m.declineOver {
		return domain.ChargeResult{
			Status: domain.PaymentDeclined,
			Reason: fmt.Sprintf("card_declined: amount %s exceeds the simulated limit", amount),
		}, nil
	}
	return domain.ChargeResult{
		Status: domain.PaymentApproved,
		Ref:    "mock_" + idemKey,
	}, nil
}
