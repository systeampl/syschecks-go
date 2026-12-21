package syschecks

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/systeampl/syschecks-go/models"
)

// Run Now: Checks.RunCheckNow (POST /api/checks/{id}/run-now) queues an
// immediate run and returns its RunId; Checks.GetCheckRun reads it back and
// Checks.WaitForCheckRun polls until it is terminal. A refused run (per-check
// cooldown, a run still pending, more than 5 requests a minute per user or 30
// a minute per organization) is an *Error with RateLimited() true and
// RetryAfter set from the Retry-After header.

const (
	// DefaultRunWaitTimeout is how long WaitForCheckRun waits by default. The
	// server times a run out at its deadline_at (3 minutes for checks run by
	// geo locations or private agents).
	DefaultRunWaitTimeout = 4 * time.Minute
	// DefaultRunPollInterval is the default delay between polls.
	DefaultRunPollInterval = 3 * time.Second
	// MinRunPollInterval is the shortest delay between polls: the run status
	// endpoint allows 30 requests a minute, so a smaller PollInterval is raised
	// to this floor.
	MinRunPollInterval = 3 * time.Second
)

// ErrRunWaitTimeout is returned (wrapped) by WaitForCheckRun when the run is
// still queued or running after the wait timeout.
var ErrRunWaitTimeout = errors.New("syschecks: check run did not finish in time")

// RunWaitOptions tunes WaitForCheckRun. A nil *RunWaitOptions or zero fields
// use DefaultRunWaitTimeout and DefaultRunPollInterval. A PollInterval below
// MinRunPollInterval is raised to it.
type RunWaitOptions struct {
	Timeout      time.Duration
	PollInterval time.Duration
}

// CheckRunTerminal reports whether a run status is final: succeeded (Result
// set), failed or timeout (Error set).
func CheckRunTerminal(status models.CheckRunResponseStatus) bool {
	switch status {
	case models.CheckRunResponseStatusSucceeded, models.CheckRunResponseStatusFailed, models.CheckRunResponseStatusTimeout:
		return true
	}
	return false
}

// waitClock is replaced in tests.
var waitClock = struct {
	now   func() time.Time
	after func(time.Duration) <-chan time.Time
}{time.Now, time.After}

// WaitForCheckRun polls GET /api/checks/{checkId}/runs/{runId} until the run
// reaches a terminal status and returns it (a failed or timed-out run is
// returned with a nil error; check its Status and Error). When a poll is rate
// limited (HTTP 429) it waits the server's RetryAfter and keeps polling. When the run is still pending after
// the timeout it returns the last run read (possibly nil) and an error that
// wraps ErrRunWaitTimeout. Cancelling ctx stops the wait with ctx.Err().
func (r *Checks) WaitForCheckRun(ctx context.Context, checkId int, runId string, opts *RunWaitOptions) (*models.CheckRunResponse, error) {
	timeout, interval := DefaultRunWaitTimeout, DefaultRunPollInterval
	if opts != nil && opts.Timeout > 0 {
		timeout = opts.Timeout
	}
	if opts != nil && opts.PollInterval > 0 {
		interval = max(opts.PollInterval, MinRunPollInterval)
	}
	deadline := waitClock.now().Add(timeout)
	var last *models.CheckRunResponse
	for {
		delay := interval
		run, err := r.GetCheckRun(ctx, checkId, runId)
		if err != nil {
			var apiErr *Error
			if !errors.As(err, &apiErr) || !apiErr.RateLimited() {
				return last, err
			}
			if apiErr.RetryAfter > delay {
				delay = apiErr.RetryAfter
			}
		} else {
			last = run
			if CheckRunTerminal(run.Status) {
				return run, nil
			}
		}
		if waitClock.now().Add(delay).After(deadline) {
			status := "unknown"
			if last != nil {
				status = string(last.Status)
			}
			return last, fmt.Errorf("%w: run %s of check %d after %s (last status: %s)", ErrRunWaitTimeout, runId, checkId, timeout, status)
		}
		select {
		case <-ctx.Done():
			return last, ctx.Err()
		case <-waitClock.after(delay):
		}
	}
}
