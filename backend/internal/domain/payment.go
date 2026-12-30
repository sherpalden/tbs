package domain

// PaymentStatus is the outcome of a charge attempt.
type PaymentStatus string

const (
	PaymentApproved PaymentStatus = "APPROVED"
	PaymentDeclined PaymentStatus = "DECLINED"
)

// ChargeResult is what a payment gateway returns. Ref is the provider's
// reference for the charge (stored on the booking for reconciliation).
type ChargeResult struct {
	Status PaymentStatus
	Ref    string
}
