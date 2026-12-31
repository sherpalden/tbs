package httpapi

import (
	"net/http"
	"strconv"

	"github.com/sherpalden/tbs/backend/internal/paging"
)

const (
	defaultPageLimit = 20
	maxPageLimit     = 100
)

// parseLimit reads ?limit= (default 20, clamped to [1, 100]).
func parseLimit(r *http.Request) int {
	n, err := strconv.Atoi(r.URL.Query().Get("limit"))
	switch {
	case err != nil || n < 1:
		return defaultPageLimit
	case n > maxPageLimit:
		return maxPageLimit
	default:
		return n
	}
}

// parseCursor reads ?cursor= into a paging.Cursor (nil on the first page).
func parseCursor(r *http.Request) (*paging.Cursor, error) {
	c, err := paging.Decode(r.URL.Query().Get("cursor"))
	if err != nil {
		return nil, errBadRequest("invalid cursor")
	}
	return c, nil
}

// pageResponse is the envelope for cursor-paginated lists. nextCursor is omitted
// on the last page.
type pageResponse struct {
	Items      any    `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}

// nextToken encodes a page's next cursor, or "" when there are no more rows.
func nextToken(next *paging.Cursor) string {
	if next == nil {
		return ""
	}
	return paging.Encode(*next)
}
