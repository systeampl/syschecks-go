package syschecks

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/systeampl/syschecks-go/models"
)

// EventStream is a live reader over the /api/events server-sent event stream.
// Iterate with Next, read the current payload with Event, and always Close it.
//
//	stream, err := sc.Events.EventStream(ctx)
//	if err != nil {
//		return err
//	}
//	defer stream.Close()
//	for stream.Next() {
//		fmt.Println(string(stream.Event()))
//	}
//	return stream.Err()
type EventStream struct {
	resp *http.Response
	sc   *bufio.Scanner
	cur  json.RawMessage
	err  error
}

// EventStream opens the SSE stream. The connection stays open until Close is
// called or ctx is cancelled. The stream is not modelled in the OpenAPI spec,
// so this is hand-written rather than generated.
func (r *Events) EventStream(ctx context.Context) (*EventStream, error) {
	core, ok := r.c.ClientInterface.(*models.Client)
	if !ok {
		return nil, errors.New("syschecks: cannot access underlying client for streaming")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(core.Server, "/")+"/api/events", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/event-stream")
	for _, edit := range core.RequestEditors {
		if err := edit(ctx, req); err != nil {
			return nil, err
		}
	}

	resp, err := core.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return nil, newError(resp.StatusCode, body, resp)
	}

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	return &EventStream{resp: resp, sc: sc}, nil
}

// Next advances to the next event, returning false when the stream ends or on
// error (check Err). The payload is then available from Event.
func (s *EventStream) Next() bool {
	var data []string
	for s.sc.Scan() {
		line := strings.TrimRight(s.sc.Text(), "\r")
		if line == "" {
			if len(data) > 0 {
				s.cur = json.RawMessage(strings.Join(data, "\n"))
				return true
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if after, ok := strings.CutPrefix(line, "data:"); ok {
			data = append(data, strings.TrimSpace(after))
		}
	}
	if err := s.sc.Err(); err != nil {
		s.err = err
	}
	return false
}

// Event returns the payload of the current event: the raw bytes of the joined
// data frame, which is JSON when the server sends JSON.
func (s *EventStream) Event() json.RawMessage { return s.cur }

// Err returns the first error encountered while reading the stream, if any.
func (s *EventStream) Err() error { return s.err }

// Close releases the underlying connection.
func (s *EventStream) Close() error { return s.resp.Body.Close() }
