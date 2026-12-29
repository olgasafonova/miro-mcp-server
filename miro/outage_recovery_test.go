package miro

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

// What happens to an endpoint after Miro was down. The first call after the
// pause is a test request; however it ends, the endpoint must come back.

// brokenCircuit returns a breaker with the default settings that just opened.
func brokenCircuit() *CircuitBreaker {
	cb := NewCircuitBreaker(DefaultCircuitBreakerConfig())
	for range cb.config.FailureThreshold {
		cb.RecordFailure()
	}
	return cb
}

// mustAllow lets one request through, or stops the test.
func mustAllow(t *testing.T, cb *CircuitBreaker) {
	t.Helper()
	if err := cb.Allow(); err != nil {
		t.Fatalf("the request was refused: %v", err)
	}
}

func TestCircuitBreaker_RecoversAfterFailedTestRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cb := brokenCircuit()
		for range 3 {
			time.Sleep(cb.config.Timeout)
			mustAllow(t, cb)
			cb.RecordFailure()
			if err := cb.Allow(); !errors.Is(err, ErrCircuitOpen) {
				t.Errorf("after a failed test request got %v, want ErrCircuitOpen", err)
			}
		}

		time.Sleep(cb.config.Timeout)
		for range cb.config.SuccessThreshold {
			mustAllow(t, cb)
			cb.RecordSuccess()
		}

		if got := cb.State(); got != CircuitClosed {
			t.Errorf("state is %v, want closed", got)
		}
		if got := cb.Stats().CircuitOpenings; got != 4 {
			t.Errorf("counted %d openings, want the outage and three failed tests", got)
		}
	})
}

func TestCircuitBreaker_ReplacesATestRequestThatNeverReports(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cb := brokenCircuit()
		time.Sleep(cb.config.Timeout)
		mustAllow(t, cb)

		time.Sleep(cb.config.Timeout - time.Second)
		if err := cb.Allow(); !errors.Is(err, ErrTooManyRequests) {
			t.Errorf("while the test request may still answer got %v, want ErrTooManyRequests", err)
		}
		time.Sleep(time.Second)
		mustAllow(t, cb)
	})
}

// Both the lost test request and its replacement report back in the end. That
// must not leave room for a second test request at the same time.
func TestCircuitBreaker_LateReportFreesNoExtraSlot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cb := brokenCircuit()
		cb.config.SuccessThreshold = 3 // two reports must not close it
		for range 2 {
			time.Sleep(cb.config.Timeout)
			mustAllow(t, cb)
		}

		cb.RecordSuccess()
		cb.RecordSuccess()

		mustAllow(t, cb)
		if err := cb.Allow(); !errors.Is(err, ErrTooManyRequests) {
			t.Errorf("got %v for a second test request, want ErrTooManyRequests", err)
		}
	})
}

// answered makes a call and waits for Miro's answer.
func answered(c *Client) error { return sendJSON(context.Background(), c) }

// gaveUp makes a call that is cancelled while it waits for a free slot.
func gaveUp(c *Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	for range cap(c.semaphore) {
		c.semaphore <- struct{}{}
	}
	err := sendJSON(ctx, c)
	for range cap(c.semaphore) {
		<-c.semaphore
	}
	return err
}

func TestRequest_EndpointComesBackAfterAnOutage(t *testing.T) {
	tests := []struct {
		name      string
		firstCall func(*Client) error
		status    int
	}{
		{"still down", answered, http.StatusInternalServerError},
		{"wrong board", answered, http.StatusNotFound},
		{"caller gave up", gaveUp, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				status := http.StatusInternalServerError
				c, _ := newFakeMiro(t, func(sentRequest) (int, string) { return status, `{}` })
				breakCircuit(t, c)

				time.Sleep(time.Minute)
				status = tt.status
				if err := tt.firstCall(c); err == nil || errors.Is(err, ErrCircuitOpen) {
					t.Fatalf("the first call after the pause got %v, want it tried and failed", err)
				}

				time.Sleep(time.Minute)
				status = http.StatusOK
				if err := answered(c); err != nil {
					t.Errorf("Miro is back, but the endpoint is still blocked: %v", err)
				}
			})
		})
	}
}

// breakCircuit calls a Miro that is down until the client stops trying.
func breakCircuit(t *testing.T, c *Client) {
	t.Helper()
	for range DefaultCircuitBreakerConfig().FailureThreshold {
		_ = answered(c)
	}
	if err := answered(c); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("got %v during the outage, want ErrCircuitOpen", err)
	}
}
