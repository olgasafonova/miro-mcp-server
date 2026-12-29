package miro

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// Deleting a group with its items. Miro's spec names the parameter
// delete_items and keeps the items when it is missing.

func TestDeleteGroup_TellsMiroWhatHappensToTheItems(t *testing.T) {
	tests := []struct {
		name        string
		deleteItems bool
		query       string
		message     string
	}{
		{"delete them", true, "delete_items=true", "Group and its items deleted"},
		{"keep them", false, "", "Group deleted, items ungrouped"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, fake := newFakeMiro(t, always(http.StatusNoContent, ""))

			got, err := c.DeleteGroup(context.Background(), DeleteGroupArgs{BoardID: "b1", GroupID: "7", DeleteItems: tt.deleteItems})
			if err != nil {
				t.Fatal(err)
			}

			if query := fake.only(t).query; query != tt.query {
				t.Errorf("sent the query %q, want %q", query, tt.query)
			}
			if got.Message != tt.message {
				t.Errorf("message is %q, want %q", got.Message, tt.message)
			}
		})
	}
}

func TestDeleteGroup_DeletedItemsLeaveTheCache(t *testing.T) {
	ctx := context.Background()
	c, _ := newFakeMiro(t, always(http.StatusOK, `{"id":"1","type":"text"}`))
	c.cacheConfig.ItemTTL = time.Hour
	item := GetItemArgs{BoardID: "b1", ItemID: "1"}
	if _, err := c.GetItem(ctx, item); err != nil {
		t.Fatal(err)
	}

	if _, err := c.DeleteGroup(ctx, DeleteGroupArgs{BoardID: "b1", GroupID: "7", DeleteItems: true}); err != nil {
		t.Fatal(err)
	}

	if cached, ok := c.cache.Get(CacheKeyItem("b1", "1")); ok {
		t.Errorf("the deleted item is still in the cache: %+v", cached)
	}
}
