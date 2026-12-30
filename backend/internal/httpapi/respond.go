package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sherpalden/tbs/backend/internal/domain"
)

// badRequest wraps a shape-validation failure from the HTTP edge so it maps to
// 400 without being confused with a domain error.
type badRequest struct{ msg string }

func (e badRequest) Error() string { return e.msg }

func errBadRequest(msg string) error { return badRequest{msg: msg} }

// writeJSON encodes v as a JSON response with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError translates an error into an HTTP status + JSON body. This is the
// single place transport-agnostic domain errors become HTTP codes, so handlers
// stay free of status-code logic.
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.As(err, &badRequest{}),
		errors.Is(err, domain.ErrInvalidQuantity),
		errors.Is(err, domain.ErrUnknownTier),
		errors.Is(err, domain.ErrNoItems),
		errors.Is(err, domain.ErrDuplicateTier),
		errors.Is(err, domain.ErrTooManyTickets),
		errors.Is(err, domain.ErrMissingUser),
		errors.Is(err, domain.ErrMissingIdempotencyKey):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrEventNotFound),
		errors.Is(err, domain.ErrBookingNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrSoldOut):
		status = http.StatusConflict // 409: nothing the client can fix by retrying
	case errors.Is(err, domain.ErrSalesClosed):
		status = http.StatusGone // 410: the event is no longer selling
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
