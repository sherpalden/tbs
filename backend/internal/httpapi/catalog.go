package httpapi

import (
	"net/http"

	"github.com/sherpalden/tbs/backend/internal/catalog"
	"github.com/sherpalden/tbs/backend/internal/domain"
)

type catalogHandler struct {
	svc *catalog.Service
}

// --- response DTOs: the API contract, deliberately separate from domain types ---

type eventResponse struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Venue         string `json:"venue"`
	StartsAt      string `json:"startsAt"`
	SalesDeadline string `json:"salesDeadline"`
}

type tierResponse struct {
	Tier       string `json:"tier"`
	PriceCents int64  `json:"priceCents"`
	Capacity   int    `json:"capacity"`
	Available  int    `json:"available"`
	Sold       int    `json:"sold"`
}

func (h *catalogHandler) listEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.svc.ListEvents(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]eventResponse, 0, len(events))
	for _, e := range events {
		out = append(out, toEventResponse(e))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *catalogHandler) eventTiers(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("id")
	tiers, err := h.svc.EventTiers(r.Context(), eventID)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]tierResponse, 0, len(tiers))
	for _, t := range tiers {
		out = append(out, tierResponse{
			Tier:       string(t.Tier),
			PriceCents: t.PriceCents,
			Capacity:   t.Capacity,
			Available:  t.Available,
			Sold:       t.Sold(),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func toEventResponse(e domain.Event) eventResponse {
	return eventResponse{
		ID:            e.ID,
		Name:          e.Name,
		Venue:         e.Venue,
		StartsAt:      e.StartsAt.Format("2006-01-02T15:04:05Z07:00"),
		SalesDeadline: e.SalesDeadline.Format("2006-01-02T15:04:05Z07:00"),
	}
}
