package syschecks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Error is returned when the API responds with an unexpected (non-2xx) status.
// Body holds the raw response payload, which for validation failures is the
// JSON-encoded detail returned by the API.
//
// RetryAfter is how long the server asked the client to wait before retrying:
// the Retry-After header (seconds or an HTTP date), or the "retry_after" field
// of the body when the header is missing. It is set on HTTP 429 (cooldowns and
// rate limits, see RateLimited) and is zero when the server gave no hint.
type Error struct {
	StatusCode int
	Body       []byte
	RetryAfter time.Duration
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

// RateLimited reports whether the API refused the request with HTTP 429 Too
// Many Requests: a cooldown (for example Run Now on a check that ran recently
// or still has a run pending) or a request rate limit. Retry after RetryAfter.
func (e *Error) RateLimited() bool {
	return e.StatusCode == http.StatusTooManyRequests
}

// Detail returns the API's human-readable message (the "detail" string of the
// JSON body), or "" when the body carries none.
func (e *Error) Detail() string {
	var body struct {
		Detail any `json:"detail"`
	}
	if json.Unmarshal(e.Body, &body) != nil {
		return ""
	}
	if s, ok := body.Detail.(string); ok {
		return s
	}
	return ""
}

func newError(status int, body []byte, resp *http.Response) *Error {
	e := &Error{StatusCode: status, Body: body}
	if resp != nil {
		e.RetryAfter = parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
	}
	if e.RetryAfter == 0 {
		var b struct {
			RetryAfter json.Number `json:"retry_after"`
		}
		if json.Unmarshal(body, &b) == nil {
			if secs, err := b.RetryAfter.Int64(); err == nil && secs > 0 {
				e.RetryAfter = time.Duration(secs) * time.Second
			}
		}
	}
	return e
}

func parseRetryAfter(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs > 0 {
			return time.Duration(secs) * time.Second
		}
		return 0
	}
	if t, err := http.ParseTime(v); err == nil && t.After(now) {
		return t.Sub(now).Round(time.Second)
	}
	return 0
}
