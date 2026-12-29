package miro

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"
)

// Optional arguments that change where or how an item is drawn have to reach
// Miro under the name and in the place its API expects.
func TestOptionalArgumentsReachMiro(t *testing.T) {
	x, y, width := 10.0, 20.0, 300.0
	link := strPtr("https://example.com/new")
	center := map[string]any{"x": x, "y": y, "origin": "center"}
	onlyWidth := map[string]any{"width": width}
	tests := []struct {
		name string
		call func(context.Context, *Client, string) error
		want map[string]any
	}{
		{"app card width", op((*Client).UpdateAppCard, func(b string) UpdateAppCardArgs { return UpdateAppCardArgs{BoardID: b, ItemID: "1", Width: &width} }),
			map[string]any{"geometry": onlyWidth}},
		{"document", op((*Client).UpdateDocument, func(b string) UpdateDocumentArgs {
			return UpdateDocumentArgs{BoardID: b, ItemID: "1", URL: link, X: &x, Y: &y, Width: &width}
		}), map[string]any{"data.documentUrl": *link, "position": center, "geometry": onlyWidth}},
		{"image", op((*Client).UpdateImage, func(b string) UpdateImageArgs {
			return UpdateImageArgs{BoardID: b, ItemID: "1", URL: link, X: &x, Y: &y, Width: &width}
		}), map[string]any{"data.url": *link, "position": center, "geometry": onlyWidth}},
		{"moved embed", op((*Client).UpdateEmbed, func(b string) UpdateEmbedArgs { return UpdateEmbedArgs{BoardID: b, ItemID: "1", X: &x, Y: &y} }),
			map[string]any{"position": center}},
		{"embed height", op((*Client).CreateEmbed, func(b string) CreateEmbedArgs { return CreateEmbedArgs{BoardID: b, URL: *link, Height: 200} }),
			map[string]any{"geometry": map[string]any{"height": 200.0}}},
		{"mindmap node view", op((*Client).CreateMindmapNode, func(b string) CreateMindmapNodeArgs {
			return CreateMindmapNodeArgs{BoardID: b, Content: "x", NodeView: "bubble"}
		}), map[string]any{"data.nodeView.type": "bubble"}},
		{"invitation message", op((*Client).ShareBoard, func(b string) ShareBoardArgs {
			return ShareBoardArgs{BoardID: b, Email: "jane@example.com", Message: "Have a look"}
		}), map[string]any{"message": "Have a look"}},
		{"shape font size", op((*Client).CreateShape, func(b string) CreateShapeArgs { return CreateShapeArgs{BoardID: b, Shape: "circle", FontSize: 24} }),
			map[string]any{"style.fontSize": "24"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, fake := newFakeMiro(t, always(http.StatusOK, `{"id":"1"}`))

			if err := tt.call(context.Background(), c, "b1"); err != nil {
				t.Fatal(err)
			}

			wantInBody(t, fake.only(t).body, tt.want)
		})
	}
}

// wantInBody checks the values at the given dotted paths of a request body.
func wantInBody(t *testing.T, body any, want map[string]any) {
	t.Helper()
	for path, value := range want {
		if got := dig(body, path); !reflect.DeepEqual(got, value) {
			t.Errorf("%s is %v, want %v (body %v)", path, got, value, body)
		}
	}
}

func TestGetOrgAuditLogs_SortingIsCaseInsensitive(t *testing.T) {
	c, fake := newFakeMiro(t, always(http.StatusOK, "{}"))

	_, err := c.GetOrgAuditLogs(context.Background(), GetOrgAuditLogsArgs{
		CreatedAfter: "2026-08-01T00:00:00Z", CreatedBefore: "2026-08-02T00:00:00Z", Sorting: " desc ",
	})
	if err != nil {
		t.Fatal(err)
	}

	query, err := url.ParseQuery(fake.only(t).query)
	if err != nil {
		t.Fatal(err)
	}
	if got := query.Get("sorting"); got != "DESC" {
		t.Errorf("sorting is %q, want DESC", got)
	}
}

func TestExportRequestID(t *testing.T) {
	const id = "5f1b7e0a-0000-4000-8000-000000000001"
	if got := exportRequestID(id); got != id {
		t.Errorf("got %q, want the caller's %q; a new one would start a second export", got, id)
	}
	if a, b := exportRequestID(""), exportRequestID(""); a == "" || a == b {
		t.Errorf("generated %q and %q, want two different IDs", a, b)
	}
}

func TestErrorHints_LeaveSuccessAlone(t *testing.T) {
	if err := wrapEnterpriseAuditErr(nil); err != nil {
		t.Errorf("audit log: got %v, want nil", err)
	}
	if err := wrapExperimentalCommentErr(nil); err != nil {
		t.Errorf("comments: got %v, want nil", err)
	}
}

func TestErrorHints_OnlyOnMiroErrors(t *testing.T) {
	if err := wrapEnterpriseAuditErr(errConnectionLost); err != errConnectionLost {
		t.Errorf("audit log: got %v, want the error unchanged", err)
	}
	if err := wrapExperimentalCommentErr(errConnectionLost); err != errConnectionLost {
		t.Errorf("comments: got %v, want the error unchanged", err)
	}
}

// Second reads within the cache lifetime are answered locally.
func TestRepeatedReadsAreCached(t *testing.T) {
	tests := []struct {
		name string
		read func(ctx context.Context, c *Client) (any, error)
	}{
		{"item", func(ctx context.Context, c *Client) (any, error) {
			return c.GetItem(ctx, GetItemArgs{BoardID: "b1", ItemID: "1"})
		}},
		{"image", func(ctx context.Context, c *Client) (any, error) {
			return c.GetImage(ctx, GetImageArgs{BoardID: "b1", ItemID: "1"})
		}},
		{"document", func(ctx context.Context, c *Client) (any, error) {
			return c.GetDocument(ctx, GetDocumentArgs{BoardID: "b1", ItemID: "1"})
		}},
		{"token", func(ctx context.Context, c *Client) (any, error) { return c.ValidateToken(ctx) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, fake := newFakeMiro(t, always(http.StatusOK, `{"id":"1","data":{"title":"Plan"}}`))
			if tt.name == "token" {
				c, fake = newFakeMiro(t, always(http.StatusOK, `{"data":[{"owner":{"id":"u1","name":"Jane"}}]}`))
			}

			first, err := tt.read(context.Background(), c)
			if err != nil {
				t.Fatal(err)
			}
			second, err := tt.read(context.Background(), c)
			if err != nil {
				t.Fatal(err)
			}

			fake.only(t)
			if !reflect.DeepEqual(first, second) {
				t.Errorf("second read gave %+v, first gave %+v", second, first)
			}
		})
	}
}

func TestCache_EvictionSkipsWhatIsAlreadyGone(t *testing.T) {
	cache := NewCache(CacheConfig{MaxEntries: 2})
	cache.Set("a", 1, time.Hour)
	cache.Set("b", 2, time.Hour)
	delete(cache.entries, "a") // still first in the access list

	if got := cache.findOldestAccessKeys(1); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("oldest key is %v, want b", got)
	}
	if got := cache.findOldestAccessKeys(0); len(got) != 0 {
		t.Errorf("asked for no keys, got %v", got)
	}
}

func TestCache_EvictsExpiredEntriesFirst(t *testing.T) {
	cache := NewCache(CacheConfig{MaxEntries: 2})
	cache.Set("oldest", 1, time.Hour)
	cache.Set("expired", 2, -time.Second)

	cache.Set("new", 3, time.Hour)

	for key, want := range map[string]bool{"oldest": true, "expired": false, "new": true} {
		if _, ok := cache.entries[key]; ok != want {
			t.Errorf("%q kept: %v, want %v", key, ok, want)
		}
	}
}
