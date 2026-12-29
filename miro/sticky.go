package miro

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// =============================================================================
// Sticky Note Operations - Create, Update
// =============================================================================

// CreateSticky creates a sticky note on a board.
func (c *Client) CreateSticky(ctx context.Context, args CreateStickyArgs) (CreateStickyResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return CreateStickyResult{}, err
	}
	if args.Content == "" {
		return CreateStickyResult{}, fmt.Errorf("content is required")
	}

	reqBody := buildStickyCreateBody(args)

	respBody, err := c.request(ctx, http.MethodPost, "/boards/"+args.BoardID+"/sticky_notes", reqBody)
	if err != nil {
		return CreateStickyResult{}, err
	}

	var sticky StickyNote
	if err := json.Unmarshal(respBody, &sticky); err != nil {
		return CreateStickyResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	// Invalidate items list cache since we added a new item
	c.cache.InvalidatePrefix("items:" + args.BoardID)

	return CreateStickyResult{
		ID:      sticky.ID,
		ItemURL: BuildItemURL(args.BoardID, sticky.ID),
		Content: sticky.Data.Content,
		Color:   sticky.Style.FillColor,
		Message: fmt.Sprintf("Created sticky note '%s'", truncate(args.Content, 30)),
	}, nil
}

// buildStickyCreateBody assembles the POST body for a sticky create.
//
// Extracted so the native bulk-create path can produce a byte-identical body
// without going through CreateSticky's HTTP call. Duplicating this mapping
// instead would put the sticky colour vocabulary (normalizeStickyColor) in two
// places, and a bulk-created sticky would drift from a singly-created one the
// first time either side changed.
func buildStickyCreateBody(args CreateStickyArgs) map[string]interface{} {
	body := map[string]interface{}{
		"data": map[string]interface{}{
			"content": args.Content,
			"shape":   "square",
		},
		"position": map[string]interface{}{
			"x":      args.X,
			"y":      args.Y,
			"origin": "center",
		},
	}
	if args.Color != "" {
		body["style"] = map[string]interface{}{
			"fillColor": normalizeStickyColor(args.Color),
		}
	}
	if args.Width > 0 {
		body["geometry"] = map[string]interface{}{
			"width": args.Width,
		}
	}
	if args.ParentID != "" {
		body["parent"] = map[string]interface{}{
			"id": args.ParentID,
		}
	}
	return body
}

// buildUpdateStickyBody assembles the PATCH body for a sticky update.
func buildUpdateStickyBody(args UpdateStickyArgs) map[string]interface{} {
	reqBody := make(map[string]interface{})

	data := make(map[string]interface{})
	if args.Content != nil {
		data["content"] = *args.Content
	}
	if args.Shape != nil {
		data["shape"] = *args.Shape
	}
	if len(data) > 0 {
		reqBody["data"] = data
	}

	if args.Color != nil {
		reqBody["style"] = map[string]interface{}{"fillColor": *args.Color}
	}

	if pos := buildPositionSection(args.X, args.Y); pos != nil {
		reqBody["position"] = pos
	}

	if args.Width != nil {
		reqBody["geometry"] = map[string]interface{}{"width": *args.Width}
	}

	applyParentField(reqBody, args.ParentID)
	return reqBody
}

// UpdateSticky updates a sticky note using the dedicated sticky_notes endpoint.
func (c *Client) UpdateSticky(ctx context.Context, args UpdateStickyArgs) (UpdateStickyResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return UpdateStickyResult{}, err
	}
	if err := ValidateItemID(args.ItemID); err != nil {
		return UpdateStickyResult{}, fmt.Errorf("invalid item_id: %w", err)
	}

	reqBody := buildUpdateStickyBody(args)
	if len(reqBody) == 0 {
		return UpdateStickyResult{
			ID:      args.ItemID,
			Message: "No changes specified",
		}, nil
	}

	path := "/boards/" + args.BoardID + "/sticky_notes/" + args.ItemID
	respBody, err := c.request(ctx, http.MethodPatch, path, reqBody)
	if err != nil {
		return UpdateStickyResult{}, err
	}

	var resp struct {
		ID   string `json:"id"`
		Data struct {
			Content string `json:"content"`
			Shape   string `json:"shape"`
		} `json:"data"`
		Style struct {
			FillColor string `json:"fillColor"`
		} `json:"style"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return UpdateStickyResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	c.cache.InvalidateItem(args.BoardID, args.ItemID)

	return UpdateStickyResult{
		ID:      resp.ID,
		Content: resp.Data.Content,
		Shape:   resp.Data.Shape,
		Color:   resp.Style.FillColor,
		Message: "Sticky note updated successfully",
	}, nil
}

// normalizeStickyColor converts color names to Miro's expected format.
//
// A name Miro has maps to itself. Miro keeps a full and a light version of
// yellow, green, blue and pink as separate colors, so "green" must not become
// "light_green". Only the names Miro does not have are translated.
func normalizeStickyColor(color string) string {
	colorMap := map[string]string{
		"yellow":       "yellow",
		"light_yellow": "light_yellow",
		"green":        "green",
		"light_green":  "light_green",
		"dark_green":   "dark_green",
		"blue":         "blue",
		"light_blue":   "light_blue",
		"dark_blue":    "dark_blue",
		"pink":         "pink",
		"light_pink":   "light_pink",
		"violet":       "violet",
		"orange":       "orange",
		"red":          "red",
		"gray":         "gray",
		"cyan":         "cyan",
		"black":        "black",

		// Not Miro names.
		"purple": "violet",
		"grey":   "gray",
	}

	lower := strings.ToLower(color)
	if mapped, ok := colorMap[lower]; ok {
		return mapped
	}
	return color // Return as-is if not in map
}
