package miro

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// =============================================================================
// Image Operations - Create, Get, Update
// =============================================================================

// urlItem is a new board item whose content comes from a URL: an image or a
// document.
type urlItem struct {
	url      string
	title    string
	x        float64
	y        float64
	width    float64
	parentID string
}

// buildCreateURLItemBody assembles the POST body for a URL-backed item create.
// Images and documents share this exact payload shape: data.url, optional
// data.title, a centered position, optional geometry.width and optional parent.
func buildCreateURLItemBody(item urlItem) map[string]interface{} {
	data := map[string]interface{}{
		"url": item.url,
	}
	if item.title != "" {
		data["title"] = item.title
	}

	reqBody := map[string]interface{}{
		"data": data,
		"position": map[string]interface{}{
			"x":      item.x,
			"y":      item.y,
			"origin": "center",
		},
	}
	if item.width > 0 {
		reqBody["geometry"] = map[string]interface{}{
			"width": item.width,
		}
	}
	if item.parentID != "" {
		reqBody["parent"] = map[string]interface{}{
			"id": item.parentID,
		}
	}
	return reqBody
}

// CreateImage creates an image on a board from a URL.
func (c *Client) CreateImage(ctx context.Context, args CreateImageArgs) (CreateImageResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return CreateImageResult{}, err
	}
	if args.URL == "" {
		return CreateImageResult{}, fmt.Errorf("url is required")
	}

	reqBody := buildCreateURLItemBody(urlItem{url: args.URL, title: args.Title, x: args.X, y: args.Y, width: args.Width, parentID: args.ParentID})
	respBody, err := c.request(ctx, http.MethodPost, "/boards/"+args.BoardID+"/images", reqBody)
	if err != nil {
		return CreateImageResult{}, err
	}

	var image Image
	if err := json.Unmarshal(respBody, &image); err != nil {
		return CreateImageResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	title := image.Data.Title
	if title == "" {
		title = "image"
	}

	// Invalidate items list cache
	c.cache.InvalidatePrefix("items:" + args.BoardID)

	return CreateImageResult{
		ID:      image.ID,
		ItemURL: BuildItemURL(args.BoardID, image.ID),
		Title:   title,
		URL:     image.Data.ImageURL,
		Message: fmt.Sprintf("Added image '%s'", truncate(title, 30)),
	}, nil
}

// GetImage retrieves details of a specific image item.
func (c *Client) GetImage(ctx context.Context, args GetImageArgs) (GetImageResult, error) {
	return fetchItem(ctx, c, itemRef{boardID: args.BoardID, collection: "images", itemID: args.ItemID}, imageDetails)
}

// imageItemResponse mirrors the API's image item payload.
type imageItemResponse struct {
	ID       string `json:"id"`
	Position *struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	} `json:"position"`
	Geometry *struct {
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	} `json:"geometry"`
	Data struct {
		Title    string `json:"title"`
		ImageURL string `json:"imageUrl"`
	} `json:"data"`
	ParentID string `json:"parentId"`
}

// imageDetails projects the API payload onto the get result.
func imageDetails(resp imageItemResponse) GetImageResult {
	result := GetImageResult{
		ID:       resp.ID,
		Title:    resp.Data.Title,
		ImageURL: resp.Data.ImageURL,
		ParentID: resp.ParentID,
		Message:  "Image retrieved successfully",
	}
	if resp.Position != nil {
		result.X = resp.Position.X
		result.Y = resp.Position.Y
	}
	if resp.Geometry != nil {
		result.Width = resp.Geometry.Width
		result.Height = resp.Geometry.Height
	}
	return result
}

// buildUpdateImageBody assembles the PATCH body for an image update.
func buildUpdateImageBody(args UpdateImageArgs) map[string]interface{} {
	reqBody := make(map[string]interface{})

	data := make(map[string]interface{})
	if args.Title != nil {
		data["title"] = *args.Title
	}
	if args.URL != nil {
		data["url"] = *args.URL
	}
	if len(data) > 0 {
		reqBody["data"] = data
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

// UpdateImage updates an image using the dedicated images endpoint.
func (c *Client) UpdateImage(ctx context.Context, args UpdateImageArgs) (UpdateImageResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return UpdateImageResult{}, err
	}
	if err := ValidateItemID(args.ItemID); err != nil {
		return UpdateImageResult{}, fmt.Errorf("invalid item_id: %w", err)
	}

	reqBody := buildUpdateImageBody(args)
	if len(reqBody) == 0 {
		return UpdateImageResult{
			ID:      args.ItemID,
			Message: "No changes specified",
		}, nil
	}

	ref := itemRef{boardID: args.BoardID, collection: "images", itemID: args.ItemID}
	resp, err := patchItem[imageItemResponse](ctx, c, ref, reqBody)
	if err != nil {
		return UpdateImageResult{}, err
	}

	return UpdateImageResult{
		ID:      resp.ID,
		Title:   resp.Data.Title,
		URL:     resp.Data.ImageURL,
		Message: "Image updated successfully",
	}, nil
}
