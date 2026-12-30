package domain

import "errors"

// Domain errors. These are transport-agnostic: the HTTP adapter maps them to
// status codes (httpapi/respond.go), and the service returns them so that tests
// and non-HTTP callers get the same semantics.
var (
	ErrUnknownTier     = errors.New("unknown tier")
	ErrInvalidQuantity = errors.New("quantity must be >= 1")
	ErrTooManyTickets  = errors.New("too many tickets in one order")
	ErrNoItems         = errors.New("booking must contain at least one item")
	ErrDuplicateTier   = errors.New("duplicate tier in booking")
	ErrMissingUser     = errors.New("user is required")

	ErrEventNotFound   = errors.New("event not found")
	ErrBookingNotFound = errors.New("booking not found")
	ErrSalesClosed     = errors.New("sales deadline has passed")
	ErrSoldOut         = errors.New("insufficient inventory")

	ErrMissingIdempotencyKey = errors.New("idempotency key is required")
	ErrPaymentDeclined       = errors.New("payment declined")
)

// MaxTicketsPerOrder caps a single booking to curb abuse. This is a business
// policy, so it lives in the domain and is enforced as an invariant (not only at
// the HTTP edge).
const MaxTicketsPerOrder = 10
