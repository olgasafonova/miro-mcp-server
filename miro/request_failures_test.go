package miro

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// What happens to a request that can't be sent or whose answer is lost.
// JSON and multipart requests share the rules, so they share the tests.

type sendFunc func(ctx context.Context, c *Client) error

func sendJSON(ctx context.Context, c *Client) error {
	_, err := c.request(ctx, http.MethodGet, "/boards/b1", nil)
	return err
}

func sendMultipart(ctx context.Context, c *Client) error {
	_, err := c.requestMultipart(ctx, multipartRequest{method: http.MethodPost, path: "/boards/b1", body: strings.NewReader("x")})
	return err
}

func forEachRequestKind(t *testing.T, test func(t *testing.T, send sendFunc)) {
	t.Run("json", func(t *testing.T) { test(t, sendJSON) })
	t.Run("multipart", func(t *testing.T) { test(t, sendMultipart) })
}

// neverCalled is a transport for requests that must stop before the network.
func neverCalled(t *testing.T) transportFunc {
	return func(r *http.Request) (*http.Response, error) {
		t.Errorf("%s %s was sent", r.Method, r.URL)
		return nil, errConnectionLost
	}
}

func TestRequest_StopsWithoutAToken(t *testing.T) {
	c := clientOver(neverCalled(t))
	c.config.AccessToken = ""

	wantErr(t, sendJSON(context.Background(), c), "MIRO_ACCESS_TOKEN is not configured")
}

func TestRequest_StopsWhenTheBreakerIsOpen(t *testing.T) {
	forEachRequestKind(t, func(t *testing.T, send sendFunc) {
		c := clientOver(neverCalled(t))
		breaker := c.circuitBreakers.Get(extractEndpoint("/boards/b1"))
		for range DefaultCircuitBreakerConfig().FailureThreshold {
			breaker.RecordFailure()
		}

		if err := send(context.Background(), c); !errors.Is(err, ErrCircuitOpen) {
			t.Errorf("got %v, want ErrCircuitOpen", err)
		}
	})
}

func TestRequest_StopsWaitingForAFreeSlot(t *testing.T) {
	forEachRequestKind(t, func(t *testing.T, send sendFunc) {
		c := clientOver(neverCalled(t))
		for range cap(c.semaphore) {
			c.semaphore <- struct{}{}
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := send(ctx, c)

		wantErr(t, err, "waiting for rate limiter")
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got %v, want it to wrap context.Canceled", err)
		}
	})
}

// exhaustRateLimit tells the client that Miro's request budget is used up.
func exhaustRateLimit(c *Client) {
	c.rateLimiter.UpdateFromResponse(&http.Response{Header: http.Header{
		"X-Ratelimit-Limit":     {"100"},
		"X-Ratelimit-Remaining": {"0"},
		"X-Ratelimit-Reset":     {strconv.Itoa(3600)},
	}})
}

func TestRequest_StopsWaitingForTheRateLimit(t *testing.T) {
	forEachRequestKind(t, func(t *testing.T, send sendFunc) {
		synctest.Test(t, func(t *testing.T) {
			c := clientOver(neverCalled(t))
			exhaustRateLimit(c)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()

			wantErr(t, send(ctx, c), "during rate limit wait")
		})
	})
}

func TestRequest_WaitsOutTheRateLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, fake := newFakeMiro(t, always(http.StatusOK, "{}"))
		exhaustRateLimit(c)
		start := time.Now()

		if err := sendJSON(context.Background(), c); err != nil {
			t.Fatal(err)
		}

		fake.only(t)
		want := DefaultRateLimiterConfig().MaxDelay
		if waited := time.Since(start); waited != want {
			t.Errorf("waited %v, want %v", waited, want)
		}
		if avg := c.rateLimiter.Stats().AvgDelayMs; avg != float64(want.Milliseconds()) {
			t.Errorf("average delay is %v ms, want %v", avg, want.Milliseconds())
		}
	})
}

func TestRequest_TokenRefreshFails(t *testing.T) {
	forEachRequestKind(t, func(t *testing.T, send sendFunc) {
		errRefresh := errors.New("refresh token expired")
		c := clientOver(neverCalled(t)).WithTokenRefresher(&mockTokenRefresher{err: errRefresh})

		if err := send(context.Background(), c); !errors.Is(err, errRefresh) {
			t.Errorf("got %v, want it to wrap the refresh error", err)
		}
	})
}

func TestRequest_InvalidMethod(t *testing.T) {
	c := clientOver(neverCalled(t))

	_, err := c.request(context.Background(), "NOT A METHOD", "/boards", nil)
	wantErr(t, err, "failed to create request")

	_, err = c.requestMultipart(context.Background(), multipartRequest{method: "NOT A METHOD", path: "/boards"})
	wantErr(t, err, "failed to create request")
}

func TestRequest_BodyThatIsNotJSON(t *testing.T) {
	_, err := clientOver(neverCalled(t)).request(context.Background(), http.MethodPost, "/boards", math.NaN())

	wantErr(t, err, "failed to marshal request body")
}

// breakerFailures reports the failures counted against /boards/{id}.
func breakerFailures(c *Client) int64 {
	return c.circuitBreakers.Get(extractEndpoint("/boards/b1")).Stats().TotalFailures
}

func TestRequest_ConnectionFails(t *testing.T) {
	forEachRequestKind(t, func(t *testing.T, send sendFunc) {
		c := clientOver(func(*http.Request) (*http.Response, error) { return nil, errConnectionLost })

		if err := send(context.Background(), c); !errors.Is(err, errConnectionLost) {
			t.Errorf("got %v, want it to wrap the network error", err)
		}
		if n := breakerFailures(c); n != 1 {
			t.Errorf("breaker counted %d failures, want 1", n)
		}
	})
}

func TestRequest_ResponseCutShort(t *testing.T) {
	forEachRequestKind(t, func(t *testing.T, send sendFunc) {
		var hits atomic.Int64
		c := clientOver(func(*http.Request) (*http.Response, error) {
			hits.Add(1)
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: brokenBody{}}, nil
		})

		err := send(context.Background(), c)

		wantErr(t, err, "failed to read response")
		// Miro may have done the work already, so repeating it isn't safe.
		if hits.Load() != 1 {
			t.Errorf("sent %d times, want 1", hits.Load())
		}
		if n := breakerFailures(c); n != 1 {
			t.Errorf("breaker counted %d failures, want 1", n)
		}
	})
}

func TestRequest_CancelledBetweenRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, fake := newFakeMiro(t, always(http.StatusServiceUnavailable, "{}"))
		ctx, cancel := context.WithTimeout(context.Background(), BaseRetryDelay/2)
		defer cancel()

		err := sendJSON(ctx, c)

		wantErr(t, err, "during retry wait")
		fake.only(t)
	})
}

func TestRequest_GivesUpAfterMaxRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, fake := newFakeMiro(t, always(http.StatusServiceUnavailable, `{"message":"down for maintenance"}`))

		err := sendJSON(context.Background(), c)

		wantErr(t, err, "down for maintenance")
		if n := len(fake.requests()); n != MaxRetries+1 {
			t.Errorf("sent %d times, want %d", n, MaxRetries+1)
		}
	})
}
