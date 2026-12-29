package tools

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"math"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/olgasafonova/miro-mcp-server/miro"
	"github.com/olgasafonova/miro-mcp-server/miro/audit"
	"github.com/olgasafonova/miro-mcp-server/miro/desirepath"
)

// =============================================================================
// Audit log and schema failures
// =============================================================================

func TestToolCall_SucceedsWhenTheAuditLogFails(t *testing.T) {
	var logged bytes.Buffer
	registry := NewHandlerRegistry(&MockClient{}, slog.New(slog.NewTextHandler(&logged, nil))).
		WithAuditLogger(&MockAuditLogger{LogFn: func(context.Context, audit.Event) error {
			return errors.New("disk is full")
		}})

	runMCPSession(t, registry, func(ctx context.Context, session *mcp.ClientSession) {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "miro_list_boards", Arguments: map[string]any{}})
		if err != nil || result.IsError {
			t.Errorf("the call failed along with the audit log: %+v, %v", result, err)
		}
	})
	if !strings.Contains(logged.String(), "disk is full") {
		t.Error("the audit failure was not logged")
	}
}

func TestHeaderAnnotatedSchema_PanicsOnArgumentsWithoutASchema(t *testing.T) {
	defer func() {
		if got, _ := recover().(string); !strings.Contains(got, "tool miro_x: inferring input schema") {
			t.Errorf("panic = %q, want one that names the tool", got)
		}
	}()
	headerAnnotatedSchema[func()](ToolSpec{Name: "miro_x"})
}

// =============================================================================
// Argument normalization: when in doubt, keep what the caller sent
// =============================================================================

func TestNormalizeArgs_KeepsTheArgumentsItCannotImprove(t *testing.T) {
	request := func(arguments string) *mcp.CallToolRequest {
		return &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Arguments: []byte(arguments)}}
	}
	whitespace := []desirepath.Normalizer{&desirepath.WhitespaceNormalizer{}}
	tests := []struct {
		name        string
		normalizers []desirepath.Normalizer
		req         *mcp.CallToolRequest
	}{
		{"no normalizers", nil, request(`{"board_id": " other "}`)},
		{"no request", whitespace, nil},
		{"no parameters", whitespace, &mcp.CallToolRequest{}},
		{"no arguments", whitespace, request("")},
		{"arguments are not JSON", whitespace, request(`{"board_id"`)},
		{"nothing to normalize", whitespace, request(`{"board_id": "other"}`)},
		{"result does not fit the tool", whitespace, request(`{"board_id": 7, "name": " x "}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := desirepath.NewLogger(desirepath.Config{Enabled: true}, testLogger())
			registry := newTestRegistry(&MockClient{}).WithDesirePathLogger(events, tt.normalizers)

			sent := miro.GetBoardArgs{BoardID: "sent"}
			if got := normalizeArgs(registry, "miro_get_board", tt.req, sent); got != sent {
				t.Errorf("arguments became %+v, want them as sent", got)
			}
		})
	}
}

func TestRemarshalArgs_KeepsTheArgumentsWhenANumberIsNotJSON(t *testing.T) {
	sent := miro.GetBoardArgs{BoardID: "sent"}
	if got := remarshalArgs(map[string]any{"x": math.NaN()}, sent, testLogger()); got != sent {
		t.Errorf("arguments became %+v, want them as sent", got)
	}
}

// =============================================================================
// Reports and search messages
// =============================================================================

func TestGetDesirePathReport_FiltersAndLimitsRecentEvents(t *testing.T) {
	events := desirepath.NewLogger(desirepath.Config{Enabled: true}, testLogger())
	for range 3 {
		events.Log(desirepath.Event{Tool: "miro_get_board", Rule: "whitespace"})
		events.Log(desirepath.Event{Tool: "miro_get_board", Rule: "camel_to_snake"})
	}
	registry := newTestRegistry(&MockClient{}).WithDesirePathLogger(events, nil)

	report, err := registry.GetDesirePathReport(t.Context(), miro.GetDesirePathReportArgs{Rule: "whitespace", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.RecentEvents) != 1 {
		t.Errorf("got %d events, want the limit of 1", len(report.RecentEvents))
	}
	for _, e := range report.RecentEvents {
		if e.Rule != "whitespace" {
			t.Errorf("got an event of rule %q, want only whitespace", e.Rule)
		}
	}
}

func TestSearchTools_MessageSaysWhatWasSearched(t *testing.T) {
	tests := []struct {
		args ToolSearchArgs
		want string
	}{
		{ToolSearchArgs{Query: "zebra", Category: "tags"}, `No tools matched query "zebra" in category "tags"`},
		{ToolSearchArgs{Query: "zebra"}, `No tools matched query "zebra"`},
		{ToolSearchArgs{Category: "zebra"}, `No tools in category "zebra"`},
		{ToolSearchArgs{Category: "export", Limit: 2}, `Found 2 tools in category "export"`},
		{ToolSearchArgs{Query: "tag", Category: "tags", Limit: 1}, `Found 1 tools matching "tag" in category "tags"`},
	}
	for _, tt := range tests {
		result, err := newTestRegistry(&MockClient{}).SearchTools(t.Context(), tt.args)
		if err != nil || result.Message != tt.want {
			t.Errorf("%+v: message %q (error %v), want %q", tt.args, result.Message, err, tt.want)
		}
	}
	if got := buildSearchMessage(ToolSearchArgs{}, nil); got != `Found 0 tools matching ""` {
		t.Errorf("nothing searched, nothing found: %q", got)
	}
}

func TestComputeScore_EmptyTermMatchesNothing(t *testing.T) {
	if got := computeScore(searchTestTools[0], []string{""}); got != 0 {
		t.Errorf("score = %v, want 0: every text contains the empty string", got)
	}
}

func TestShortenDescription_Empty(t *testing.T) {
	if got := shortenDescription("", 10); got != "" {
		t.Errorf("got %q, want nothing", got)
	}
}

func TestShareAllowlist_EmailSource(t *testing.T) {
	allow := NewShareAllowlist(nil, "unset")
	if got := allow.EmailSource(); got != "" {
		t.Errorf("source = %q without an email list, want none", got)
	}
	if got := allow.WithEmails([]string{"a@example.com"}, "MIRO_SHARE_ALLOWED_EMAILS").EmailSource(); got != "MIRO_SHARE_ALLOWED_EMAILS" {
		t.Errorf("source = %q, want the variable's name", got)
	}
}
