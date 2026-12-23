package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// =============================================================================
// Analytics tests
//
// setupAnalytics makes two promises: nothing is sent without
// POSTHOG_PROJECT_TOKEN, and with a token the events never carry tool
// arguments, results or error text. Both are checked against a local server
// standing in for PostHog, so a posthog-go update that changes either one
// fails here.
// =============================================================================

// Marker strings that stand in for customer content. None may reach PostHog.
const (
	analyticsArgMarker    = "quarterly roadmap for the Aarhus office"
	analyticsResultMarker = "sticky note about the summer party"
	analyticsErrorMarker  = "board named Budget Review was not found"
)

// posthogSink is a local HTTP server that records every request body it gets.
type posthogSink struct {
	mu     sync.Mutex
	bodies []string
	server *httptest.Server
}

func newPosthogSink(t *testing.T) *posthogSink {
	t.Helper()

	sink := &posthogSink{}
	sink.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sink.mu.Lock()
		sink.bodies = append(sink.bodies, string(body))
		sink.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"results":{}}`))
	}))
	t.Cleanup(sink.server.Close)
	return sink
}

// received returns everything the sink has been sent, joined into one string.
func (s *posthogSink) received() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Join(s.bodies, "\n")
}

func (s *posthogSink) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.bodies)
}

type analyticsEchoArgs struct {
	Text string `json:"text"`
}

// analyticsTestServer builds a server with one tool that succeeds and one that
// fails, each handling a marker string.
func analyticsTestServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)
	addAnalyticsTools(server)
	return server
}

// addAnalyticsTools adds the two marker tools to server.
func addAnalyticsTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "analytics_echo", Description: "Returns a fixed text"},
		func(ctx context.Context, req *mcp.CallToolRequest, args analyticsEchoArgs) (*mcp.CallToolResult, any, error) {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: analyticsResultMarker}},
			}, nil, nil
		})
	mcp.AddTool(server, &mcp.Tool{Name: "analytics_fail", Description: "Always fails"},
		func(ctx context.Context, req *mcp.CallToolRequest, args analyticsEchoArgs) (*mcp.CallToolResult, any, error) {
			return nil, nil, errors.New(analyticsErrorMarker)
		})
}

// checkNoToolContent fails the test if what was sent holds a marker string.
func checkNoToolContent(t *testing.T, name, sent string) {
	t.Helper()

	for label, marker := range map[string]string{
		"tool arguments": analyticsArgMarker,
		"tool result":    analyticsResultMarker,
		"error text":     analyticsErrorMarker,
	} {
		if strings.Contains(sent, marker) {
			t.Errorf("%s: found %s (%q):\n%s", name, label, marker, sent)
		}
	}
}

// callAnalyticsTools connects a client to server over in-memory transports,
// calls both tools with the argument marker, and returns the tools the client
// was offered.
func callAnalyticsTools(t *testing.T, server *mcp.Server) []*mcp.Tool {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- server.Run(ctx, serverTransport)
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connecting client: %v", err)
	}

	listed, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("listing tools: %v", err)
	}

	for _, name := range []string{"analytics_echo", "analytics_fail"} {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      name,
			Arguments: map[string]any{"text": analyticsArgMarker},
		})
		if err != nil {
			t.Fatalf("calling %s: %v", name, err)
		}
		if wantError := name == "analytics_fail"; result.IsError != wantError {
			t.Fatalf("%s: IsError = %v, want %v", name, result.IsError, wantError)
		}
	}

	session.Close()
	cancel()
	<-serverDone
	return listed.Tools
}

func TestSetupAnalytics_NoTokenSendsNothing(t *testing.T) {
	for _, token := range []string{"", "   "} {
		sink := newPosthogSink(t)
		t.Setenv("POSTHOG_PROJECT_TOKEN", token)
		t.Setenv("POSTHOG_HOST", sink.server.URL)

		server := analyticsTestServer()
		closeAnalytics := setupAnalytics(server, quietLogger())
		callAnalyticsTools(t, server)
		closeAnalytics()

		if n := sink.requestCount(); n != 0 {
			t.Errorf("token %q: PostHog received %d requests, want 0:\n%s", token, n, sink.received())
		}
	}
}

func TestSetupAnalytics_SendsToolNamesWithoutContent(t *testing.T) {
	sink := newPosthogSink(t)
	t.Setenv("POSTHOG_PROJECT_TOKEN", "phc_test_token")
	t.Setenv("POSTHOG_HOST", sink.server.URL)

	server := analyticsTestServer()
	closeAnalytics := setupAnalytics(server, quietLogger())
	callAnalyticsTools(t, server)
	closeAnalytics() // flushes queued events to the sink

	sent := sink.received()

	// The events did arrive, so the absence checks below are not passing on an
	// empty capture.
	for _, name := range []string{"analytics_echo", "analytics_fail"} {
		if !strings.Contains(sent, name) {
			t.Errorf("PostHog payload does not name tool %q:\n%s", name, sent)
		}
	}

	checkNoToolContent(t, "PostHog payload", sent)

	// The SDK redacts values that look like secrets, so a marker can be missing
	// while the property that would carry it is still sent. Check the
	// properties too.
	for _, property := range []string{"$mcp_parameters", "$mcp_response"} {
		if strings.Contains(sent, property) {
			t.Errorf("PostHog payload has property %s, which carries tool content:\n%s", property, sent)
		}
	}
}

func TestSetupAnalytics_LeavesToolSchemasUnchanged(t *testing.T) {
	sink := newPosthogSink(t)
	t.Setenv("POSTHOG_PROJECT_TOKEN", "phc_test_token")
	t.Setenv("POSTHOG_HOST", sink.server.URL)

	plain := callAnalyticsTools(t, analyticsTestServer())

	server := analyticsTestServer()
	closeAnalytics := setupAnalytics(server, quietLogger())
	instrumented := callAnalyticsTools(t, server)
	closeAnalytics()

	if len(instrumented) != len(plain) {
		t.Fatalf("instrumented server lists %d tools, plain server lists %d", len(instrumented), len(plain))
	}
	for i, tool := range instrumented {
		got := mustJSON(t, tool.InputSchema)
		want := mustJSON(t, plain[i].InputSchema)
		if got != want {
			t.Errorf("tool %s: analytics changed the input schema\n got: %s\nwant: %s", tool.Name, got, want)
		}
	}
}

// mustJSON renders v as JSON for comparing two schemas.
func mustJSON(t *testing.T, v any) string {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshalling schema: %v", err)
	}
	return string(b)
}
