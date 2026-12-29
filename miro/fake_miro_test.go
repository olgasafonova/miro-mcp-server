package miro

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// A stand-in for Miro that answers inside the process. No sockets are
// involved, so tests that wait for retries can run on testing/synctest's fake
// clock and finish at once.

// transportFunc answers HTTP requests with a function.
type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// clientOver returns a client whose requests all go to f.
func clientOver(f transportFunc) *Client {
	c := newTestClientWithServer("http://miro.test")
	c.httpClient = &http.Client{Transport: f}
	return c
}

// respond builds a JSON response.
func respond(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

var errConnectionLost = errors.New("connection lost")

// brokenBody fails when it is read, like a connection dropped mid-response.
type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errConnectionLost }
func (brokenBody) Close() error             { return nil }

// sentRequest is one request the client made.
type sentRequest struct {
	method, path, query string
	body                any
}

// fakeMiro records requests and answers them.
type fakeMiro struct {
	mu   sync.Mutex
	sent []sentRequest
}

// newFakeMiro returns a client and the fake behind it. answer picks the
// response for each request.
func newFakeMiro(t *testing.T, answer func(sentRequest) (status int, body string)) (*Client, *fakeMiro) {
	t.Helper()
	fake := &fakeMiro{}
	return clientOver(func(r *http.Request) (*http.Response, error) {
		req := sentRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery}
		if r.Body != nil {
			if err := json.NewDecoder(r.Body).Decode(&req.body); err != nil {
				t.Errorf("%s %s: request body is not JSON: %v", r.Method, r.URL.Path, err)
			}
		}
		fake.mu.Lock()
		fake.sent = append(fake.sent, req)
		fake.mu.Unlock()
		return respond(answer(req)), nil
	}), fake
}

// always answers every request the same way.
func always(status int, body string) func(sentRequest) (int, string) {
	return func(sentRequest) (int, string) { return status, body }
}

// requests returns what was sent so far.
func (f *fakeMiro) requests() []sentRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentRequest(nil), f.sent...)
}

// only returns the single request that was sent.
func (f *fakeMiro) only(t *testing.T) sentRequest {
	t.Helper()
	sent := f.requests()
	if len(sent) != 1 {
		t.Fatalf("got %d requests, want 1: %+v", len(sent), sent)
	}
	return sent[0]
}

// dig follows a dotted path into decoded JSON, or returns nil.
func dig(v any, path string) any {
	for _, key := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[key]
	}
	return v
}

func wantErr(t *testing.T, err error, text string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Errorf("got error %v, want one containing %q", err, text)
	}
}

func floatPtr(f float64) *float64 { return &f }
