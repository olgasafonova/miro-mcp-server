package miro

import (
	"context"
	"net/http"
	"testing"
)

// GetItem, GetImage and GetDocument keep their answers under the same key, so
// each has to cope with an answer that another one left there.

func TestGetItem_AfterTheSameItemWasReadAsAnotherType(t *testing.T) {
	ctx := context.Background()
	readers := map[string]func(*Client) error{
		"image": func(c *Client) error {
			_, err := c.GetImage(ctx, GetImageArgs{BoardID: "b1", ItemID: "i1"})
			return err
		},
		"document": func(c *Client) error {
			_, err := c.GetDocument(ctx, GetDocumentArgs{BoardID: "b1", ItemID: "i1"})
			return err
		},
	}
	for itemType, read := range readers {
		t.Run(itemType, func(t *testing.T) {
			c, _ := newFakeMiro(t, always(http.StatusOK, `{"id":"i1","type":"`+itemType+`"}`))
			if err := read(c); err != nil {
				t.Fatal(err)
			}

			got, err := c.GetItem(ctx, GetItemArgs{BoardID: "b1", ItemID: "i1"})

			if err != nil {
				t.Fatal(err)
			}
			if got.ID != "i1" || got.Type != itemType {
				t.Errorf("got item %q of type %q, want i1 of type %q", got.ID, got.Type, itemType)
			}
		})
	}
}
