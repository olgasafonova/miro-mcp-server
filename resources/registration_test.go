package resources

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	miroclient "github.com/olgasafonova/miro-mcp-server/miro"
)

// connect registers every resource on a real server and returns a client
// session for it.
func connect(t *testing.T, client *MockClient) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)
	NewRegistry(client).RegisterAll(server)

	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := server.Connect(t.Context(), serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil).Connect(t.Context(), clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

// TestRegisterAll_RoutesEachAddressToItsOwnHandler guards against two
// templates that both match an address, or a handler wired to the wrong one.
func TestRegisterAll_RoutesEachAddressToItsOwnHandler(t *testing.T) {
	session := connect(t, &MockClient{})

	for uri, want := range map[string]string{
		"miro://board/uXjVabc":        "Board summary retrieved",
		"miro://board/uXjVabc/items":  "Items retrieved",
		"miro://board/uXjVabc/frames": "Test Frame",
	} {
		result, err := session.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: uri})
		if err != nil {
			t.Errorf("reading %s: %v", uri, err)
			continue
		}
		if got := result.Contents[0].Text; !strings.Contains(got, want) {
			t.Errorf("%s returned the wrong content, without %q:\n%s", uri, want, got)
		}
	}
}

// handlers returns the three handlers with the ending of their addresses.
func handlers(client *MockClient) map[string]resourceHandler {
	r := NewRegistry(client)
	return map[string]resourceHandler{
		"":        r.handleBoardResource,
		"/items":  r.handleBoardItemsResource,
		"/frames": r.handleBoardFramesResource,
	}
}

// TestHandlers_RefuseAddressesThatAreNotABoard checks that a crafted address
// never reaches the Miro API.
func TestHandlers_RefuseAddressesThatAreNotABoard(t *testing.T) {
	client := &MockClient{
		GetBoardSummaryFn: func(context.Context, miroclient.GetBoardSummaryArgs) (miroclient.GetBoardSummaryResult, error) {
			t.Error("a refused address reached GetBoardSummary")
			return miroclient.GetBoardSummaryResult{}, nil
		},
		ListAllItemsFn: func(context.Context, miroclient.ListAllItemsArgs) (miroclient.ListAllItemsResult, error) {
			t.Error("a refused address reached ListAllItems")
			return miroclient.ListAllItemsResult{}, nil
		},
		ListItemsFn: func(context.Context, miroclient.ListItemsArgs) (miroclient.ListItemsResult, error) {
			t.Error("a refused address reached ListItems")
			return miroclient.ListItemsResult{}, nil
		},
	}
	for ending, handler := range handlers(client) {
		assertReadFails(t, handler, "https://miro.com/app/board/uXjVabc"+ending)
		assertReadFails(t, handler, "miro://board/abc?team_id=victim"+ending)
	}
}

func TestHandleBoardResource_IgnoresWhatFollowsTheBoardID(t *testing.T) {
	var asked string
	client := &MockClient{GetBoardSummaryFn: func(_ context.Context, args miroclient.GetBoardSummaryArgs) (miroclient.GetBoardSummaryResult, error) {
		asked = args.BoardID
		return miroclient.GetBoardSummaryResult{}, nil
	}}

	mustReadResource(t, NewRegistry(client).handleBoardResource, "miro://board/uXjVabc/anything/else")
	if asked != "uXjVabc" {
		t.Errorf("asked Miro for board %q, want uXjVabc", asked)
	}
}

// TestHandlers_ReportContentThatIsNotJSON uses a position that JSON has no way
// to write, so the reader gets an error instead of half a document.
func TestHandlers_ReportContentThatIsNotJSON(t *testing.T) {
	items := []miroclient.ItemSummary{{ID: "1", X: math.NaN()}}
	client := &MockClient{
		GetBoardSummaryFn: func(context.Context, miroclient.GetBoardSummaryArgs) (miroclient.GetBoardSummaryResult, error) {
			return miroclient.GetBoardSummaryResult{RecentItems: items}, nil
		},
		ListAllItemsFn: func(context.Context, miroclient.ListAllItemsArgs) (miroclient.ListAllItemsResult, error) {
			return miroclient.ListAllItemsResult{Items: items}, nil
		},
		ListItemsFn: func(context.Context, miroclient.ListItemsArgs) (miroclient.ListItemsResult, error) {
			return miroclient.ListItemsResult{Items: items}, nil
		},
	}
	for ending, handler := range handlers(client) {
		assertReadFails(t, handler, "miro://board/uXjVabc"+ending)
	}
}
