package syschecks

import (
	"fmt"
	"strings"
)

// Error is returned when the API responds with an unexpected (non-2xx) status.
// Body holds the raw response payload, which for validation failures is the
// JSON-encoded detail returned by the API.
type Error struct {
	StatusCode int
	Body       []byte
}

func (e *Error) Error() string {
	msg := strings.TrimSpace(string(e.Body))
	if msg == "" {
		return fmt.Sprintf("syschecks: unexpected status %d", e.StatusCode)
	}
	if len(msg) > 512 {
		msg = msg[:512] + "…"
	}
	return fmt.Sprintf("syschecks: unexpected status %d: %s", e.StatusCode, msg)
}

func newError(status int, body []byte) *Error {
	return &Error{StatusCode: status, Body: body}
}
