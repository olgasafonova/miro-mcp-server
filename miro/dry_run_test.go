package miro

import (
	"context"
	"strings"
	"testing"
)

// A dry run previews a delete. It has to say so, and send nothing.
func TestDryRun_SendsNothing(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(c *Client) (message string, err error)
		want string
	}{
		{"board", func(c *Client) (string, error) {
			r, err := c.DeleteBoard(ctx, DeleteBoardArgs{BoardID: "b1", DryRun: true})
			return r.Message, err
		}, "delete board b1"},
		{"item", func(c *Client) (string, error) {
			r, err := c.DeleteItem(ctx, DeleteItemArgs{BoardID: "b1", ItemID: "7", DryRun: true})
			return r.Message, err
		}, "delete item 7 from board b1"},
		{"items in bulk", func(c *Client) (string, error) {
			r, err := c.BulkDelete(ctx, BulkDeleteArgs{BoardID: "b1", ItemIDs: []string{"7", "8"}, DryRun: true})
			return r.Message, err
		}, "delete 2 items from board b1"},
		{"app card", func(c *Client) (string, error) {
			r, err := c.DeleteAppCard(ctx, DeleteAppCardArgs{BoardID: "b1", ItemID: "7", DryRun: true})
			return r.Message, err
		}, "delete app card 7 from board b1"},
		{"connector", func(c *Client) (string, error) {
			r, err := c.DeleteConnector(ctx, DeleteConnectorArgs{BoardID: "b1", ConnectorID: "7", DryRun: true})
			return r.Message, err
		}, "delete connector 7 from board b1"},
		{"frame", func(c *Client) (string, error) {
			r, err := c.DeleteFrame(ctx, DeleteFrameArgs{BoardID: "b1", FrameID: "7", DryRun: true})
			return r.Message, err
		}, "delete frame 7 from board b1"},
		{"group", func(c *Client) (string, error) {
			r, err := c.DeleteGroup(ctx, DeleteGroupArgs{BoardID: "b1", GroupID: "7", DryRun: true})
			return r.Message, err
		}, "delete group 7, items would be ungrouped"},
		{"group and items", func(c *Client) (string, error) {
			r, err := c.DeleteGroup(ctx, DeleteGroupArgs{BoardID: "b1", GroupID: "7", DeleteItems: true, DryRun: true})
			return r.Message, err
		}, "delete group 7 and its items"},
		{"mindmap node", func(c *Client) (string, error) {
			r, err := c.DeleteMindmapNode(ctx, DeleteMindmapNodeArgs{BoardID: "b1", NodeID: "7", DryRun: true})
			return r.Message, err
		}, "delete mindmap node 7 from board b1"},
		{"tag", func(c *Client) (string, error) {
			r, err := c.DeleteTag(ctx, DeleteTagArgs{BoardID: "b1", TagID: "7", DryRun: true})
			return r.Message, err
		}, "delete tag 7 from board b1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, err := tt.call(clientOver(neverCalled(t)))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(message, "[DRY RUN] Would ") || !strings.Contains(message, tt.want) {
				t.Errorf("message is %q, want a dry run that would %s", message, tt.want)
			}
		})
	}
}
