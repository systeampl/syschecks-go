package syschecks

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/systeampl/syschecks-go/models"
)

const testRunID = "0b6f2a3e-7d1c-4c8e-9a51-2f4d1e0c9b77"

type step struct {
	status int
	header map[string]string
	body   string
}

// scripted serves the given responses in order (the last one repeats) and
// records each request's method and path.
func scripted(t *testing.T, steps ...step) (*Client, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var calls []string
	i := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.Path)
		s := steps[min(i, len(steps)-1)]
		i++
		mu.Unlock()
		for k, v := range s.header {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.status)
		_, _ = w.Write([]byte(s.body))
	}))
	t.Cleanup(srv.Close)
	sc, err := New(srv.URL, "pat_test")
	if err != nil {
		t.Fatal(err)
	}
	return sc, &calls
}

// fakeClock makes WaitForCheckRun's sleeps instant and records them.
func fakeClock(t *testing.T) *[]time.Duration {
	t.Helper()
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	var sleeps []time.Duration
	prev := waitClock
	waitClock.now = func() time.Time { return now }
	waitClock.after = func(d time.Duration) <-chan time.Time {
		sleeps = append(sleeps, d)
		now = now.Add(d)
		ch := make(chan time.Time, 1)
		ch <- now
		return ch
	}
	t.Cleanup(func() { waitClock = prev })
	return &sleeps
}

func runBody(status string, extra string) string {
	return `{"run_id":"` + testRunID + `","check_id":42,"status":"` + status +
		`","requested_at":"2026-12-21T10:00:00Z","deadline_at":"2026-12-21T10:03:00Z"` + extra + `}`
}

func TestRunCheckNowReturnsRunWithLocations(t *testing.T) {
	sc, calls := scripted(t, step{200, nil, `{"queued":true,"check_id":42,"check_type":"uptime","run_id":"` + testRunID +
		`","status":"queued","requested_at":"2026-12-21T10:00:00Z","deadline_at":"2026-12-21T10:03:00Z","locations":5}`})
	run, err := sc.Checks.RunCheckNow(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if (*calls)[0] != "POST /api/checks/42/run-now" {
		t.Errorf("request = %q", (*calls)[0])
	}
	if run.RunId != testRunID || run.Status != models.CheckRunNowResponseStatusQueued {
		t.Errorf("run = %+v", run)
	}
	if run.Locations == nil || *run.Locations != 5 {
		t.Errorf("locations = %v, want 5", run.Locations)
	}
}

func TestRunCheckNow429ExposesRetryAfterAndDetail(t *testing.T) {
	detail := "This check runs on its monitoring locations at most once every 60 seconds on demand, and not while a previous run is pending. Try again in 17 seconds."
	sc, _ := scripted(t, step{429, map[string]string{"Retry-After": "17"}, `{"detail":"` + detail + `"}`})
	_, err := sc.Checks.RunCheckNow(context.Background(), 42)
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *Error", err)
	}
	if !apiErr.RateLimited() || apiErr.StatusCode != 429 {
		t.Errorf("RateLimited() = %v, status = %d", apiErr.RateLimited(), apiErr.StatusCode)
	}
	if apiErr.RetryAfter != 17*time.Second {
		t.Errorf("RetryAfter = %v, want 17s", apiErr.RetryAfter)
	}
	if apiErr.Detail() != detail {
		t.Errorf("Detail() = %q", apiErr.Detail())
	}
}

func TestRetryAfterFallsBackToBody(t *testing.T) {
	sc, _ := scripted(t, step{429, nil, `{"error":"rate_limit_exceeded","detail":"Rate limit exceeded: 5 per 1 minute","retry_after":42}`})
	_, err := sc.Checks.RunCheckNow(context.Background(), 42)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.RetryAfter != 42*time.Second {
		t.Fatalf("err = %#v, want RetryAfter 42s", err)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	cases := map[string]time.Duration{
		"":                              0,
		"0":                             0,
		"-3":                            0,
		"junk":                          0,
		"30":                            30 * time.Second,
		"Mon, 21 Dec 2026 10:00:45 GMT": 45 * time.Second,
		"Mon, 21 Dec 2026 09:59:00 GMT": 0,
	}
	for in, want := range cases {
		if got := parseRetryAfter(in, now); got != want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestOtherErrorsAreNotRateLimited(t *testing.T) {
	sc, _ := scripted(t, step{400, nil, `{"detail":"Heartbeat checks cannot be run manually"}`})
	_, err := sc.Checks.RunCheckNow(context.Background(), 42)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.RateLimited() || apiErr.RetryAfter != 0 {
		t.Fatalf("err = %#v", err)
	}
}

func TestGetCheckRun(t *testing.T) {
	sc, calls := scripted(t, step{200, nil, runBody("succeeded", `,"result":{"status":"up","response_time_ms":120}`)})
	run, err := sc.Checks.GetCheckRun(context.Background(), 42, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	if (*calls)[0] != "GET /api/checks/42/runs/"+testRunID {
		t.Errorf("request = %q", (*calls)[0])
	}
	if run.Result == nil || run.Result.Status != "up" || *run.Result.ResponseTimeMs != 120 {
		t.Errorf("result = %+v", run.Result)
	}
}

func TestWaitForCheckRunPollsUntilTerminal(t *testing.T) {
	sleeps := fakeClock(t)
	sc, calls := scripted(t,
		step{200, nil, runBody("queued", "")},
		step{200, nil, runBody("running", "")},
		step{200, nil, runBody("succeeded", `,"result":{"status":"down","message":"HTTP 503"}`)},
	)
	run, err := sc.Checks.WaitForCheckRun(context.Background(), 42, testRunID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != models.CheckRunResponseStatusSucceeded || run.Result.Status != "down" {
		t.Errorf("run = %+v", run)
	}
	if len(*calls) != 3 || len(*sleeps) != 2 || (*sleeps)[0] != DefaultRunPollInterval {
		t.Errorf("calls = %v, sleeps = %v", *calls, *sleeps)
	}
}

func TestWaitForCheckRunReturnsFailedAndTimeoutRuns(t *testing.T) {
	for _, status := range []string{"failed", "timeout"} {
		fakeClock(t)
		sc, _ := scripted(t, step{200, nil, runBody(status, `,"error":"No monitoring location reported a result within 3 minutes."`)})
		run, err := sc.Checks.WaitForCheckRun(context.Background(), 42, testRunID, nil)
		if err != nil {
			t.Fatalf("%s: %v", status, err)
		}
		if string(run.Status) != status || run.Error == nil {
			t.Errorf("%s: run = %+v", status, run)
		}
	}
}

func TestWaitForCheckRunHonoursRetryAfterOnPoll(t *testing.T) {
	sleeps := fakeClock(t)
	sc, _ := scripted(t,
		step{429, map[string]string{"Retry-After": "10"}, `{"detail":"Rate limit exceeded: 30 per 1 minute"}`},
		step{200, nil, runBody("succeeded", `,"result":{"status":"up"}`)},
	)
	run, err := sc.Checks.WaitForCheckRun(context.Background(), 42, testRunID, &RunWaitOptions{PollInterval: time.Second})
	if err != nil || run.Status != models.CheckRunResponseStatusSucceeded {
		t.Fatalf("run = %+v, err = %v", run, err)
	}
	if len(*sleeps) != 1 || (*sleeps)[0] != 10*time.Second {
		t.Errorf("sleeps = %v, want [10s]", *sleeps)
	}
}

func TestWaitForCheckRunPollIntervalFloor(t *testing.T) {
	for _, requested := range []time.Duration{time.Nanosecond, 500 * time.Millisecond, time.Second, 2900 * time.Millisecond} {
		sleeps := fakeClock(t)
		sc, _ := scripted(t,
			step{200, nil, runBody("running", "")},
			step{200, nil, runBody("running", "")},
			step{200, nil, runBody("succeeded", `,"result":{"status":"up"}`)},
		)
		if _, err := sc.Checks.WaitForCheckRun(context.Background(), 42, testRunID, &RunWaitOptions{PollInterval: requested}); err != nil {
			t.Fatal(err)
		}
		if len(*sleeps) != 2 || (*sleeps)[0] != MinRunPollInterval || (*sleeps)[1] != MinRunPollInterval {
			t.Errorf("PollInterval %v: sleeps = %v, want two of %v", requested, *sleeps, MinRunPollInterval)
		}
	}
}

func TestWaitForCheckRunKeepsPollingThroughRepeated429(t *testing.T) {
	sleeps := fakeClock(t)
	limited := step{429, map[string]string{"Retry-After": "5"}, `{"detail":"Rate limit exceeded: 30 per 1 minute"}`}
	sc, _ := scripted(t, limited, limited, step{200, nil, runBody("succeeded", `,"result":{"status":"up"}`)})
	run, err := sc.Checks.WaitForCheckRun(context.Background(), 42, testRunID, nil)
	if err != nil || run.Status != models.CheckRunResponseStatusSucceeded {
		t.Fatalf("run = %+v, err = %v", run, err)
	}
	if len(*sleeps) != 2 || (*sleeps)[0] != 5*time.Second || (*sleeps)[1] != 5*time.Second {
		t.Errorf("sleeps = %v, want [5s 5s]", *sleeps)
	}
}

func TestWaitForCheckRunTimesOut(t *testing.T) {
	fakeClock(t)
	sc, _ := scripted(t, step{200, nil, runBody("running", "")})
	run, err := sc.Checks.WaitForCheckRun(context.Background(), 42, testRunID, &RunWaitOptions{Timeout: 10 * time.Second})
	if !errors.Is(err, ErrRunWaitTimeout) {
		t.Fatalf("err = %v, want ErrRunWaitTimeout", err)
	}
	if run == nil || run.Status != models.CheckRunResponseStatusRunning {
		t.Errorf("last run = %+v", run)
	}
}

func TestWaitForCheckRunStopsOnOtherErrors(t *testing.T) {
	fakeClock(t)
	sc, _ := scripted(t, step{404, nil, `{"detail":"Run not found"}`})
	_, err := sc.Checks.WaitForCheckRun(context.Background(), 42, testRunID, nil)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 {
		t.Fatalf("err = %v, want 404", err)
	}
}

func TestWaitForCheckRunHonoursContext(t *testing.T) {
	sc, _ := scripted(t, step{200, nil, runBody("running", "")})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := sc.Checks.WaitForCheckRun(ctx, 42, testRunID, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}
