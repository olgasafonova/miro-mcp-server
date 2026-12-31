package miro

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// =============================================================================
// Shared requests for one board item - get, update, delete
// =============================================================================

// itemRef names one item on a board and the collection that serves it, such
// as "images" or "documents".
type itemRef struct {
	boardID    string
	collection string
	itemID     string
}

func (r itemRef) path() string {
	return "/boards/" + r.boardID + "/" + r.collection + "/" + r.itemID
}

// fetchItem reads one item through the cache; project turns the API payload
// into the tool result. The collections share a cache entry per item, so an
// entry of another result type counts as a miss.
func fetchItem[Payload, Result any](ctx context.Context, c *Client, ref itemRef, project func(Payload) Result) (Result, error) {
	var none Result
	if err := ValidateBoardID(ref.boardID); err != nil {
		return none, err
	}
	if err := ValidateItemID(ref.itemID); err != nil {
		return none, err
	}

	cacheKey := CacheKeyItem(ref.boardID, ref.itemID)
	if cached, ok := c.cache.Get(cacheKey); ok {
		if result, ok := cached.(Result); ok {
			return result, nil
		}
	}

	respBody, err := c.request(ctx, http.MethodGet, ref.path(), nil)
	if err != nil {
		return none, err
	}

	var payload Payload
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return none, fmt.Errorf("failed to parse response: %w", err)
	}

	result := project(payload)
	c.cache.Set(cacheKey, result, c.cacheConfig.ItemTTL)
	return result, nil
}

// patchItem sends an update for one item, drops it from the cache and returns
// the API's answer.
func patchItem[Payload any](ctx context.Context, c *Client, ref itemRef, reqBody map[string]any) (Payload, error) {
	var payload Payload
	respBody, err := c.request(ctx, http.MethodPatch, ref.path(), reqBody)
	if err != nil {
		return payload, err
	}
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return payload, fmt.Errorf("failed to parse response: %w", err)
	}

	c.cache.InvalidateItem(ref.boardID, ref.itemID)
	return payload, nil
}

// itemDelete describes the removal of one item.
type itemDelete struct {
	itemRef
	idArg       string // tool argument that carries the ID, for the error text
	label       string // what the item is called in messages, capitalized
	cachePrefix string // list cache to drop, without the board ID
	dryRun      bool
	send        func(ctx context.Context, method, path string, body any) ([]byte, error)
}

// deleteOutcome has the fields of DeleteConnectorResult, DeleteFrameResult and
// DeleteMindmapNodeResult, so it converts to each of them.
type deleteOutcome struct {
	Success bool
	ID      string
	Message string
}

// deleteByID removes one item, or only says what it would remove on a dry run.
func (c *Client) deleteByID(ctx context.Context, del itemDelete) (deleteOutcome, error) {
	if err := ValidateBoardID(del.boardID); err != nil {
		return deleteOutcome{}, err
	}
	if del.itemID == "" {
		return deleteOutcome{}, fmt.Errorf("%s is required", del.idArg)
	}

	kind := strings.ToLower(del.label)
	if del.dryRun {
		return deleteOutcome{
			Success: true,
			ID:      del.itemID,
			Message: "[DRY RUN] Would delete " + kind + " " + del.itemID + " from board " + del.boardID,
		}, nil
	}

	if _, err := del.send(ctx, http.MethodDelete, del.path(), nil); err != nil {
		return deleteOutcome{
			ID:      del.itemID,
			Message: fmt.Sprintf("Failed to delete %s: %v", kind, err),
		}, err
	}

	c.cache.InvalidatePrefix(del.cachePrefix + del.boardID)

	return deleteOutcome{
		Success: true,
		ID:      del.itemID,
		Message: del.label + " deleted successfully",
	}, nil
}
