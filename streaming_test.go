package syschecks_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEventStream(t *testing.T) {
	var gotPath, gotAccept, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAccept = r.Header.Get("Accept")
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "text/event-stream")
		// heartbeat comment, a JSON event, a plain-string event, and a
		// multi-line data event.
		_, _ = io.WriteString(w, ": ping\n\ndata: {\"type\":\"up\"}\n\ndata: hello\n\ndata: a\ndata: b\n\n")
	}))
	defer srv.Close()

	sc := mustClient(t, srv.URL)
	stream, err := sc.Events.EventStream(context.Background())
	if err != nil {
		t.Fatalf("EventStream: %v", err)
	}
	defer stream.Close()

	var got []string
	for stream.Next() {
		got = append(got, string(stream.Event()))
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream error: %v", err)
	}

	want := []string{`{"type":"up"}`, "hello", "a\nb"}
	if len(got) != len(want) {
		t.Fatalf("got %d events %q, want %d %q", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	if gotPath != "/api/events" {
		t.Errorf("path = %q, want /api/events", gotPath)
	}
	if gotAccept != "text/event-stream" {
		t.Errorf("Accept = %q, want text/event-stream", gotAccept)
	}
	if gotAuth != "Bearer pat_test" {
		t.Errorf("Authorization = %q, want Bearer pat_test", gotAuth)
	}
}
