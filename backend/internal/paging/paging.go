// Package paging provides keyset (cursor) pagination primitives shared by the
// list endpoints. A cursor is a (sort timestamp, id) pair: the timestamp is the
// sort key and the id is a unique tiebreaker, so the position is stable even
// when rows share a timestamp or new rows are inserted.
package paging

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

// Cursor is an opaque keyset position, encoded as a base64 token in API
// responses and decoded back on the next request.
type Cursor struct {
	Time time.Time
	ID   string
}

// Page is one slice of a cursor-paginated list. Next is nil on the last page.
type Page[T any] struct {
	Items []T
	Next  *Cursor
}

// NewPage trims an over-fetched slice (query for limit+1 rows) down to limit and
// derives the next cursor from the last kept row via key. If items holds limit
// or fewer rows, there is no next page.
func NewPage[T any](items []T, limit int, key func(T) Cursor) Page[T] {
	if limit > 0 && len(items) > limit {
		kept := items[:limit]
		next := key(kept[limit-1])
		return Page[T]{Items: kept, Next: &next}
	}
	return Page[T]{Items: items}
}

// ErrInvalidCursor is returned by Decode for a malformed token.
var ErrInvalidCursor = errors.New("invalid cursor")

const sep = "|"

// Encode renders a cursor as an opaque base64url token.
func Encode(c Cursor) string {
	raw := c.Time.UTC().Format(time.RFC3339Nano) + sep + c.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// Decode parses a token produced by Encode. An empty token yields (nil, nil) —
// the first page.
func Decode(token string) (*Cursor, error) {
	if token == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, ErrInvalidCursor
	}
	tsPart, id, found := strings.Cut(string(raw), sep)
	if !found {
		return nil, ErrInvalidCursor
	}
	ts, err := time.Parse(time.RFC3339Nano, tsPart)
	if err != nil {
		return nil, ErrInvalidCursor
	}
	return &Cursor{Time: ts, ID: id}, nil
}
