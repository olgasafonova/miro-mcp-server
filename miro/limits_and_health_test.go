package miro

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

// Small decisions behind retries, metrics and health reports.

func TestRateLimiter_IgnoresUnreadableHeaders(t *testing.T) {
	limiter := NewAdaptiveRateLimiter(DefaultRateLimiterConfig())
	before := limiter.State()

	limiter.UpdateFromResponse(&http.Response{Header: http.Header{
		"X-Ratelimit-Limit": {"many"}, "X-Ratelimit-Remaining": {"-1"}, "X-Ratelimit-Reset": {"soon"},
	}})

	after := limiter.State()
	if after.Limit != before.Limit || after.Remaining != before.Remaining {
		t.Errorf("state went from %+v to %+v", before, after)
	}
	if !after.ResetAt.IsZero() {
		t.Errorf("reset time is %v, want none", after.ResetAt)
	}
}

func TestRetryDelay(t *testing.T) {
	if got := calculateRetryDelay(0, 7*time.Second); got != 7*time.Second {
		t.Errorf("got %v, want the 7s Miro asked for", got)
	}
	if got := calculateRetryDelay(20, 0); got != MaxRetryDelay {
		t.Errorf("got %v after many attempts, want the cap %v", got, MaxRetryDelay)
	}
	if got := retryAfterSeconds(&http.Response{Header: http.Header{"Retry-After": {"soon"}}}); got != 0 {
		t.Errorf("got %d from an unreadable header, want 0", got)
	}
}

func TestIsRetriableError(t *testing.T) {
	tests := []struct {
		status int
		err    error
		want   bool
	}{
		{0, errors.New("read tcp: connection reset by peer"), true},
		{http.StatusBadGateway, nil, true},
		{http.StatusBadRequest, nil, false},
		{0, errors.New("certificate has expired"), false},
	}
	for _, tt := range tests {
		if got := isRetriableError(tt.status, tt.err); got != tt.want {
			t.Errorf("status %d, error %v: got %v, want %v", tt.status, tt.err, got, tt.want)
		}
	}
}

func TestMetrics_DisabledCountsNothing(t *testing.T) {
	m := NewMetricsCollector()
	m.enabled = false

	m.RecordRequest(http.MethodGet, time.Second, errConnectionLost)
	m.RecordRateLimitHit()
	m.RecordRetry()

	got := m.GetMetrics()
	if counted := got.TotalRequests + got.TotalErrors + got.RateLimitHits + got.RetryCount; counted != 0 {
		t.Errorf("got %+v, want nothing counted", got)
	}
}

func TestMetrics_KeepsTheLatestDurations(t *testing.T) {
	m := NewMetricsCollector()
	for i := range 10_002 {
		m.RecordRequest(http.MethodGet, time.Duration(i)*time.Millisecond, nil)
	}

	if n := len(m.requestDurationsMs); n != 10_000 || len(m.requestDurations) != n {
		t.Fatalf("kept %d and %d durations, want 10000 of each", n, len(m.requestDurations))
	}
	if oldest := m.requestDurationsMs[0]; oldest != 2 {
		t.Errorf("the oldest kept duration is %d ms, want 2", oldest)
	}
}

func TestMetrics_ErrorsWithoutACategory(t *testing.T) {
	for _, err := range []error{errConnectionLost, &APIError{StatusCode: http.StatusFound}} {
		if got := categorizeError(err); got != "unknown" {
			t.Errorf("%v is %q, want unknown", err, got)
		}
	}
}

func TestMetrics_PercentilesOfOneRequest(t *testing.T) {
	p50, p95, p99 := calculatePercentiles([]int64{42})
	if got, want := [3]int64{p50, p95, p99}, [3]int64{42, 42, 42}; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestHealth_SlowAPIIsDegradedUntilTheNextCheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := clientOver(func(*http.Request) (*http.Response, error) {
			time.Sleep(6 * time.Second)
			return respond(http.StatusOK, `{"data":[]}`), nil
		})
		c.config.AccessToken = validTestJWT
		checker := NewHealthChecker(c, "test-server", "1.0.0")

		for _, deep := range []bool{true, false} {
			report := checker.Check(context.Background(), deep)
			api := report.Components["miro_api"]
			if report.Status != HealthStatusDegraded || api.Status != HealthStatusDegraded {
				t.Errorf("deep=%v: got %s with %+v, want degraded", deep, report.Status, api)
			}
			if api.Latency != "6s" {
				t.Errorf("deep=%v: latency %s, want 6s", deep, api.Latency)
			}
		}
	})
}

func TestHealth_InvalidConfig(t *testing.T) {
	c := clientOver(neverCalled(t))
	c.config.AccessToken = "short"

	report := NewHealthChecker(c, "test-server", "1.0.0").Check(context.Background(), false)

	if got := report.Components["config"]; report.Status != HealthStatusUnhealthy || got.Status != HealthStatusUnhealthy {
		t.Errorf("got %s with %+v, want unhealthy", report.Status, got)
	}
}

func TestFormatDaysHours_OneDay(t *testing.T) {
	if got := formatDuration(24 * time.Hour); got != "1 day" {
		t.Errorf("24 hours is %q, want 1 day", got)
	}
	if got := formatDaysOnly(1); got != "1 day" {
		t.Errorf("got %q, want 1 day", got)
	}
}

func TestExtractEndpoint_QueryRightAfterASlash(t *testing.T) {
	if got := extractEndpoint("/boards/?limit=1"); got != "/boards" {
		t.Errorf("got %q, want /boards", got)
	}
}

func TestSearchMessage_MatchesBeforeTheScanCap(t *testing.T) {
	got := boardSearch{query: "plan"}.message(3, 1000, stopScanCap)

	wantErr(t, errors.New(got), "Found 3 items matching 'plan' in the first 1000 items scanned")
}

func TestLimitsAndLinks(t *testing.T) {
	if got := effectiveListAllMax(MaxListAllItems + 1); got != MaxListAllItems {
		t.Errorf("got %d, want the cap %d", got, MaxListAllItems)
	}
	if got := BuildBoardURL(""); got != "" {
		t.Errorf("got %q for no board, want no link", got)
	}
	if columns, spacing := stickyGridDefaults(CreateStickyGridArgs{}); columns != 3 || spacing != 220 {
		t.Errorf("got %d columns %v apart, want 3 and 220", columns, spacing)
	}
}
