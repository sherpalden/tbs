package httpapi

import (
	"net/http"

	"github.com/sherpalden/tbs/backend/internal/booking"
	"github.com/sherpalden/tbs/backend/internal/catalog"
)

// NewRouter wires the HTTP routes and middleware and returns the single
// http.Handler that main serves. This constructor is the only exported surface
// of the package — DTOs, handlers, helpers, and middleware stay unexported.
func NewRouter(catalogSvc *catalog.Service, bookingSvc *booking.Service) http.Handler {
	ch := &catalogHandler{svc: catalogSvc}
	bh := &bookingHandler{svc: bookingSvc}

	mux := http.NewServeMux()
	// Method + path patterns are a stdlib feature (Go 1.22+); no router dep.
	mux.HandleFunc("GET /api/events", ch.listEvents)
	mux.HandleFunc("GET /api/events/{id}/tiers", ch.eventTiers)
	mux.HandleFunc("POST /api/bookings", bh.create)
	mux.HandleFunc("GET /api/bookings", bh.list)
	mux.HandleFunc("GET /api/bookings/{id}", bh.get)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return chain(mux, requestLogger, recoverer)
}
