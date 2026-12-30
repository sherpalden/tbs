package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/sherpalden/tbs/backend/internal/booking"
	"github.com/sherpalden/tbs/backend/internal/domain"
)

type bookingHandler struct {
	svc *booking.Service
}

// --- request/response DTOs: the HTTP contract, separate from domain types ---

type bookItemDTO struct {
	Tier     string `json:"tier"`
	Quantity int    `json:"quantity"`
}

type bookRequest struct {
	EventID string        `json:"eventId"`
	Items   []bookItemDTO `json:"items"`
}

// Validate performs shape validation at the edge (fast 400s with clear
// messages). Business rules that need state (deadline, inventory) are NOT here —
// they live in the service. Note it delegates the tier set to domain.ParseTier
// rather than hardcoding it, keeping a single source of truth.
func (r bookRequest) Validate() error {
	if r.EventID == "" {
		return errBadRequest("eventId is required")
	}
	if len(r.Items) == 0 {
		return errBadRequest("at least one item is required")
	}
	seen := make(map[string]bool, len(r.Items))
	for _, it := range r.Items {
		if _, err := domain.ParseTier(it.Tier); err != nil {
			return errBadRequest("unknown tier: " + it.Tier)
		}
		if it.Quantity < 1 {
			return errBadRequest("quantity must be >= 1")
		}
		if seen[it.Tier] {
			return errBadRequest("duplicate tier: " + it.Tier)
		}
		seen[it.Tier] = true
	}
	return nil
}

type bookingResponse struct {
	ID         string        `json:"id"`
	EventID    string        `json:"eventId"`
	UserID     string        `json:"userId"`
	Status     string        `json:"status"`
	TotalCents int64         `json:"totalCents"`
	PaymentRef string        `json:"paymentRef,omitempty"`
	Items      []bookItemDTO `json:"items,omitempty"`
}

func (h *bookingHandler) create(w http.ResponseWriter, r *http.Request) {
	var req bookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, errBadRequest("invalid JSON body"))
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, err)
		return
	}

	// Idempotency-Key makes retries safe end-to-end (booking + charge). Required.
	idemKey := r.Header.Get("Idempotency-Key")
	if idemKey == "" {
		writeError(w, domain.ErrMissingIdempotencyKey)
		return
	}

	// Mocked identity: X-User-Id stands in for the authenticated principal an
	// auth middleware would normally inject. No auth/user management is in scope.
	userID := r.Header.Get("X-User-Id")
	if userID == "" {
		writeError(w, errBadRequest("X-User-Id header is required"))
		return
	}

	items := make([]domain.BookingItem, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, domain.BookingItem{Tier: domain.Tier(it.Tier), Quantity: it.Quantity})
	}

	bk, err := h.svc.Book(r.Context(), booking.BookCommand{
		EventID:        req.EventID,
		UserID:         userID,
		Items:          items,
		IdempotencyKey: idemKey,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	// A declined payment is a normal outcome, not an error: surface it as 402
	// with the FAILED booking so the client can react.
	status := http.StatusCreated
	if bk.Status == domain.BookingFailed {
		status = http.StatusPaymentRequired
	}
	writeJSON(w, status, toBookingResponse(bk))
}

func (h *bookingHandler) get(w http.ResponseWriter, r *http.Request) {
	bk, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toBookingResponse(bk))
}

func toBookingResponse(b *domain.Booking) bookingResponse {
	items := make([]bookItemDTO, 0, len(b.Items))
	for _, it := range b.Items {
		items = append(items, bookItemDTO{Tier: string(it.Tier), Quantity: it.Quantity})
	}
	return bookingResponse{
		ID:         b.ID,
		EventID:    b.EventID,
		UserID:     b.UserID,
		Status:     string(b.Status),
		TotalCents: b.TotalCents,
		PaymentRef: b.PaymentRef,
		Items:      items,
	}
}
