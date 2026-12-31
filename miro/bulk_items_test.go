package miro

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// Bulk calls when items differ in type or some of them fail.

func TestBulkCreate_FallsBackToOneRequestPerType(t *testing.T) {
	c, fake := newFakeMiro(t, func(r sentRequest) (int, string) {
		if strings.HasSuffix(r.path, "/items/bulk") {
			return http.StatusBadRequest, `{"code":"2.0703","message":"invalid batch"}`
		}
		return http.StatusOK, `{"id":"` + r.path[strings.LastIndex(r.path, "/")+1:] + `"}`
	})

	got, err := c.BulkCreate(context.Background(), BulkCreateArgs{BoardID: "b1", Items: []BulkCreateItem{
		{Type: "shape", Shape: "circle", Content: "s"},
		{Type: "text", Content: "generic color", Color: "#FF0000"},
		{Type: "text", Content: "text color", Color: "#FF0000", TextColor: "#0000FF"},
	}})

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"shapes", "texts", "texts"}; !reflect.DeepEqual(got.ItemIDs, want) {
		t.Errorf("created %v, want one request to each of %v", got.ItemIDs, want)
	}
	colors := map[any]any{}
	for _, r := range fake.requests() {
		if strings.HasSuffix(r.path, "/texts") {
			colors[dig(r.body, "data.content")] = dig(r.body, "style.color")
		}
	}
	if want := map[any]any{"generic color": "#FF0000", "text color": "#0000FF"}; !reflect.DeepEqual(colors, want) {
		t.Errorf("text colors are %v, want %v", colors, want)
	}
}

func TestBulkCreateItemBody_RejectsWhatTheSingleCallsReject(t *testing.T) {
	tests := map[string]BulkCreateItem{
		"empty sticky":    {Type: "sticky_note"},
		"unnamed shape":   {Type: "shape"},
		"shape color":     {Type: "shape", Shape: "circle", Color: "no-such-color"},
		"shape alignment": {Type: "shape", Shape: "circle", TextAlign: "sideways"},
		"text color":      {Type: "text", Content: "x", Color: "no-such-color"},
	}
	for name, item := range tests {
		t.Run(name, func(t *testing.T) {
			if body, err := bulkCreateItemBody("b1", item); err == nil {
				t.Errorf("got %v, want an error", body)
			}
		})
	}
}

func TestBulkCreateItemBody_ShapeFontSize(t *testing.T) {
	body, err := bulkCreateItemBody("b1", BulkCreateItem{Type: "shape", Shape: "circle", FontSize: 24})
	if err != nil {
		t.Fatal(err)
	}
	if got := dig(body, "style.fontSize"); got != "24" {
		t.Errorf("fontSize is %v, want the string 24", got)
	}
}

// bareForbidden is a 403 without Miro's JSON error: the burst protection in
// front of the API, which refuses a call before Miro sees it.
const bareForbidden = ""

func TestBulkCreate_OutlastsBurstProtection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		refusals := MaxRetries + 1 // enough to use up one request's own retries
		c, fake := newFakeMiro(t, func(sentRequest) (int, string) {
			if refusals > 0 {
				refusals--
				return http.StatusForbidden, bareForbidden
			}
			return http.StatusOK, `{"data":[{"id":"1"}]}`
		})
		start := time.Now()

		got, err := c.BulkCreate(context.Background(), BulkCreateArgs{BoardID: "b1", Items: []BulkCreateItem{{Type: "text", Content: "x"}}})

		if err != nil || got.Created != 1 {
			t.Fatalf("got %+v, %v; want 1 created", got, err)
		}
		if n := len(fake.requests()); n != MaxRetries+2 {
			t.Errorf("sent %d requests, want %d", n, MaxRetries+2)
		}
		if waited := time.Since(start); waited < edgeRetryDelay {
			t.Errorf("waited %v, want at least %v before trying the batch again", waited, edgeRetryDelay)
		}
	})
}

func TestBulkCreate_CancelledDuringBurstProtection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, fake := newFakeMiro(t, always(http.StatusForbidden, bareForbidden))
		c.circuitBreakers = NewCircuitBreakerRegistry(DefaultCircuitBreakerConfig())
		// Long enough for the request's own retries (1+2+4 s), too short for
		// the wait before the second batch.
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()

		got, err := c.BulkCreate(ctx, BulkCreateArgs{BoardID: "b1", Items: []BulkCreateItem{{Type: "text", Content: "x"}}})

		if err != nil {
			t.Fatal(err)
		}
		if got.Created != 0 || len(got.FailedItems) != 1 {
			t.Errorf("got %+v, want the item reported as failed", got)
		}
		if n := len(fake.requests()); n != MaxRetries+1 {
			t.Errorf("sent %d requests, want %d", n, MaxRetries+1)
		}
	})
}

func TestBulkUpdate_EachTypeGoesToItsOwnEndpoint(t *testing.T) {
	c, fake := newFakeMiro(t, always(http.StatusOK, `{"id":"1"}`))
	text, color, frame := "new", "#FF0000", "f1"

	got, err := c.BulkUpdate(context.Background(), BulkUpdateArgs{BoardID: "b1", Items: []BulkUpdateItem{
		{ItemID: "1", Type: "sticky_note", Content: &text},
		{ItemID: "2", Type: "text", TextColor: &color},
		{ItemID: "3", X: new(float64(1)), Y: new(float64(2)), Width: new(float64(3)), Height: new(float64(4)), Color: &color, ParentID: &frame},
	}})

	if err != nil || got.Updated != 3 {
		t.Fatalf("got %+v, %v; want 3 updated", got, err)
	}
	bodies := map[string]any{}
	for _, r := range fake.requests() {
		bodies[r.path] = r.body
	}
	checks := []struct {
		path, field string
		want        any
	}{
		{"/boards/b1/sticky_notes/1", "data.content", text},
		{"/boards/b1/texts/2", "style.color", color},
		{"/boards/b1/items/3", "position.x", 1.0},
		{"/boards/b1/items/3", "position.y", 2.0},
		{"/boards/b1/items/3", "geometry", map[string]any{"width": 3.0, "height": 4.0}},
		{"/boards/b1/items/3", "style.fillColor", color},
		{"/boards/b1/items/3", "parent.id", frame},
	}
	for _, want := range checks {
		if got := dig(bodies[want.path], want.field); !reflect.DeepEqual(got, want.want) {
			t.Errorf("%s: %s is %v, want %v", want.path, want.field, got, want.want)
		}
	}
}

// failItems refuses the given items for a reason that may pass, and accepts
// the rest.
func failItems(ids ...string) func(sentRequest) (int, string) {
	return func(r sentRequest) (int, string) {
		if slices.Contains(ids, r.path[strings.LastIndex(r.path, "/")+1:]) {
			return http.StatusTooManyRequests, `{"message":"slow down"}`
		}
		return http.StatusOK, "{}"
	}
}

func TestBulkUpdate_ReportsWhatCanBeRetried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, _ := newFakeMiro(t, failItems("8"))
		text := "new"

		got, err := c.BulkUpdate(context.Background(), BulkUpdateArgs{BoardID: "b1", Items: []BulkUpdateItem{
			{ItemID: "7", Content: &text}, {ItemID: "8", Content: &text},
		}})

		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.RetriableIDs, []string{"8"}) {
			t.Errorf("RetriableIDs is %v, want 8", got.RetriableIDs)
		}
		if len(got.Errors) != 1 || !strings.HasPrefix(got.Errors[0], "item 2 (8): ") {
			t.Errorf("Errors is %q, want the second item named", got.Errors)
		}
		if want := "Updated 1 of 2 items. 1 items can be retried"; got.Message != want {
			t.Errorf("Message is %q, want %q", got.Message, want)
		}
	})
}

func TestBulkDelete_ReportsWhatCanBeRetried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, _ := newFakeMiro(t, failItems("8"))

		got, err := c.BulkDelete(context.Background(), BulkDeleteArgs{BoardID: "b1", ItemIDs: []string{"7", "8"}})

		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.ItemIDs, []string{"7"}) || !reflect.DeepEqual(got.RetriableIDs, []string{"8"}) {
			t.Errorf("deleted %v, retriable %v; want 7 and 8", got.ItemIDs, got.RetriableIDs)
		}
		if len(got.Errors) != 1 || !strings.HasPrefix(got.Errors[0], "item 2 (8): ") {
			t.Errorf("Errors is %q, want the second item named", got.Errors)
		}
	})
}
