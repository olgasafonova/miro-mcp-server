package miro

import (
	"context"
	"fmt"
)

// =============================================================================
// Composite Create Operations
// =============================================================================

// stickyGridDefaults applies grid column and spacing defaults to args.
func stickyGridDefaults(args CreateStickyGridArgs) (columns int, spacing float64) {
	columns = args.Columns
	if columns <= 0 {
		columns = 3
	}
	spacing = args.Spacing
	if spacing == 0 {
		spacing = 220
	}
	return columns, spacing
}

// buildStickyGridItems converts contents into bulk-create items at the
// computed grid positions.
func buildStickyGridItems(args CreateStickyGridArgs, columns int, spacing float64) []BulkCreateItem {
	items := make([]BulkCreateItem, len(args.Contents))
	for i, content := range args.Contents {
		row := i / columns
		col := i % columns
		items[i] = BulkCreateItem{
			Type:     "sticky_note",
			Content:  content,
			X:        args.StartX + float64(col)*spacing,
			Y:        args.StartY + float64(row)*spacing,
			Color:    args.Color,
			ParentID: args.ParentID,
		}
	}
	return items
}

// batchEnd returns the exclusive end index for a batch starting at i.
func batchEnd(i, batchSize, total int) int {
	end := i + batchSize
	if end > total {
		end = total
	}
	return end
}

// createInBatches creates items in batches of MaxBulkItems. It returns the IDs
// of the created items and the failures, whose Index is the position in items.
func (c *Client) createInBatches(ctx context.Context, boardID string, items []BulkCreateItem) (ids []string, failed []BulkItemError) {
	for start := 0; start < len(items); start += MaxBulkItems {
		result := c.createBatch(ctx, BulkCreateArgs{
			BoardID: boardID,
			Items:   items[start:batchEnd(start, MaxBulkItems, len(items))],
		})
		ids = append(ids, result.ItemIDs...)
		for _, f := range result.FailedItems {
			f.Index += start
			failed = append(failed, f)
		}
	}
	return ids, failed
}

// stickyGridMessage says how many of the total stickies were created.
func stickyGridMessage(created, total, columns, rows int) string {
	if created < total {
		return fmt.Sprintf("Created %d of %d stickies in %dx%d grid. The others are in failed_items", created, total, columns, rows)
	}
	return fmt.Sprintf("Created %d stickies in %dx%d grid", created, columns, rows)
}

// CreateStickyGrid creates multiple sticky notes in a grid layout.
func (c *Client) CreateStickyGrid(ctx context.Context, args CreateStickyGridArgs) (CreateStickyGridResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return CreateStickyGridResult{}, err
	}
	if len(args.Contents) == 0 {
		return CreateStickyGridResult{}, fmt.Errorf("at least one content item is required")
	}
	if len(args.Contents) > 50 {
		return CreateStickyGridResult{}, fmt.Errorf("maximum 50 stickies per grid")
	}

	columns, spacing := stickyGridDefaults(args)
	items := buildStickyGridItems(args, columns, spacing)
	allIDs, failed := c.createInBatches(ctx, args.BoardID, items)
	if len(failed) == len(items) {
		return CreateStickyGridResult{}, fmt.Errorf("none of the %d stickies could be confirmed as created: %s", len(items), failed[0].Message)
	}

	rows := (len(args.Contents) + columns - 1) / columns
	return CreateStickyGridResult{
		Created:     len(allIDs),
		ItemIDs:     allIDs,
		ItemURLs:    BuildItemURLs(args.BoardID, allIDs),
		Rows:        rows,
		Columns:     columns,
		FailedItems: failed,
		Message:     stickyGridMessage(len(allIDs), len(items), columns, rows),
	}, nil
}
