package booking

import (
	"context"

	"github.com/sherpalden/tbs/backend/internal/domain"
)

// PaymentGateway is a port: the booking service states what it needs from a
// payment provider, and an adapter (internal/payment) supplies it. Defined here,
// at the consumer, so booking never imports a concrete provider — main injects
// one. Swapping the mock for a real provider is a wiring change, nothing more.
type PaymentGateway interface {
	// Charge must be idempotent on idemKey: the same key must never charge
	// twice, so a retried booking is safe end-to-end. Real providers support
	// this via an idempotency key; the mock models it too.
	Charge(ctx context.Context, idemKey string, amount domain.Money) (domain.ChargeResult, error)
}
