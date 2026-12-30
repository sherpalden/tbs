package domain

// PaymentStatus is the outcome of a charge attempt.
type PaymentStatus string

const (
	PaymentApproved PaymentStatus = "APPROVED"
	PaymentDeclined PaymentStatus = "DECLINED"
)

// ChargeResult is what a payment gateway returns.
//   - Ref is the provider's reference for an approved charge (stored for
//     reconciliation).
//   - Reason is a human-readable decline reason, set when Status is
//     PaymentDeclined (stored on the booking so failures are explainable).
type ChargeResult struct {
	Status PaymentStatus
	Ref    string
	Reason string
}
