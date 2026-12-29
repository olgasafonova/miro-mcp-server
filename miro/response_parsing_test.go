package miro

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"
)

// Responses that are valid JSON but not what the happy path expects.

func TestListItems_FullDetailNamesTheAuthors(t *testing.T) {
	c, _ := newFakeMiro(t, always(http.StatusOK, `{"data":[{"id":"1","type":"text",
		"createdBy":{"id":"u1","name":"Jane"},"modifiedBy":{"id":"u2","name":"Ali"}}]}`))

	got, err := c.ListItems(context.Background(), ListItemsArgs{BoardID: "b1", DetailLevel: "full"})
	if err != nil {
		t.Fatal(err)
	}

	item := got.Items[0]
	if !reflect.DeepEqual(item.CreatedBy, &UserInfo{ID: "u1", Name: "Jane"}) {
		t.Errorf("CreatedBy is %+v", item.CreatedBy)
	}
	if !reflect.DeepEqual(item.ModifiedBy, &UserInfo{ID: "u2", Name: "Ali"}) {
		t.Errorf("ModifiedBy is %+v", item.ModifiedBy)
	}
}

func TestGetItem_NamesTheLastEditor(t *testing.T) {
	c, _ := newFakeMiro(t, always(http.StatusOK, `{"id":"1","createdBy":{"name":"Jane"},"modifiedBy":{"name":"Ali"}}`))

	got, err := c.GetItem(context.Background(), GetItemArgs{BoardID: "b1", ItemID: "1"})
	if err != nil {
		t.Fatal(err)
	}
	if got.CreatedBy != "Jane" || got.ModifiedBy != "Ali" {
		t.Errorf("got created by %q and modified by %q, want Jane and Ali", got.CreatedBy, got.ModifiedBy)
	}
}

// An entry with an unexpected type must not cost the caller the others.
func TestLists_KeepReadableEntries(t *testing.T) {
	const page = `{"data":[42,{"id":"1","type":"text"}]}`
	ctx := context.Background()

	t.Run("group items", func(t *testing.T) {
		c, _ := newFakeMiro(t, always(http.StatusOK, page))
		got, err := c.GetGroupItems(ctx, GetGroupItemsArgs{BoardID: "b1", GroupID: "g1"})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Items) != 1 || got.Items[0].ID != "1" {
			t.Errorf("got %+v, want item 1 only", got.Items)
		}
	})
	t.Run("mindmap nodes", func(t *testing.T) {
		c, _ := newFakeMiro(t, always(http.StatusOK, page))
		got, err := c.ListMindmapNodes(ctx, ListMindmapNodesArgs{BoardID: "b1"})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Nodes) != 1 || got.Nodes[0].ID != "1" {
			t.Errorf("got %+v, want node 1 only", got.Nodes)
		}
	})
	t.Run("item summary", func(t *testing.T) {
		if got := parseItemSummary([]byte("42"), true); !reflect.DeepEqual(got, ItemSummary{}) {
			t.Errorf("got %+v, want an empty summary", got)
		}
	})
}

func TestListTags_EmptyBoardIsAnEmptyList(t *testing.T) {
	c, _ := newFakeMiro(t, always(http.StatusOK, "{}"))

	got, err := c.ListTags(context.Background(), ListTagsArgs{BoardID: "b1"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("Tags is %#v, want an empty list: null fails the tool's schema", got.Tags)
	}
}

func TestUpdateTag_NeedsTheExistingTagToFillGaps(t *testing.T) {
	c, fake := newFakeMiro(t, always(http.StatusNotFound, `{"message":"no such tag"}`))

	_, err := c.UpdateTag(context.Background(), UpdateTagArgs{BoardID: "b1", TagID: "7", Title: "Urgent"})

	wantErr(t, err, "failed to fetch existing tag")
	if sent := fake.only(t); sent.method != http.MethodGet {
		t.Errorf("sent %s; writing without the old color would clear it", sent.method)
	}
}

// The last page claims there is more but holds nothing, so its offset stands
// still. Following it would read the same page until the cap.
func TestLoadAllSummaryTags_StopsWhenTheOffsetStandsStill(t *testing.T) {
	pages := map[string]string{
		"":  `{"total":4,"data":[{"id":"1"},{"id":"2"}]}`,
		"2": `{"total":4,"data":[{"id":"3"}]}`,
		"3": `{"total":4,"data":[]}`,
	}
	c, fake := newFakeMiro(t, func(r sentRequest) (int, string) {
		query, err := url.ParseQuery(r.query)
		if err != nil {
			t.Error(err)
		}
		return http.StatusOK, pages[query.Get("offset")]
	})

	tags, err := c.loadAllSummaryTags(context.Background(), "b1")

	if err != nil || len(tags) != 3 {
		t.Errorf("got %d tags, %v; want 3", len(tags), err)
	}
	if n := len(fake.requests()); n != 3 {
		t.Errorf("sent %d requests, want 3", n)
	}
}

func TestNextFindOffset_StopsWhenTheOffsetStandsStill(t *testing.T) {
	for _, offset := range []string{"", "50"} {
		if next, ok := nextFindOffset(ListBoardsResult{HasMore: true, Offset: offset}, "50"); ok {
			t.Errorf("offset %q after 50 continues to %q", offset, next)
		}
	}
}
