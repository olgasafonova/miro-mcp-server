package miro

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// =============================================================================
// Document Operations - Create, Get, Update
// =============================================================================

// CreateDocument creates a document on a board from a URL.
func (c *Client) CreateDocument(ctx context.Context, args CreateDocumentArgs) (CreateDocumentResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return CreateDocumentResult{}, err
	}
	if args.URL == "" {
		return CreateDocumentResult{}, fmt.Errorf("url is required")
	}

	reqBody := buildCreateURLItemBody(urlItem{url: args.URL, title: args.Title, x: args.X, y: args.Y, width: args.Width, parentID: args.ParentID})
	respBody, err := c.request(ctx, http.MethodPost, "/boards/"+args.BoardID+"/documents", reqBody)
	if err != nil {
		return CreateDocumentResult{}, err
	}

	var doc Document
	if err := json.Unmarshal(respBody, &doc); err != nil {
		return CreateDocumentResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	title := doc.Data.Title
	if title == "" {
		title = "document"
	}

	// Invalidate items list cache
	c.cache.InvalidatePrefix("items:" + args.BoardID)

	return CreateDocumentResult{
		ID:      doc.ID,
		ItemURL: BuildItemURL(args.BoardID, doc.ID),
		Title:   title,
		Message: fmt.Sprintf("Added document '%s'", truncate(title, 30)),
	}, nil
}

// GetDocument retrieves details of a specific document item.
func (c *Client) GetDocument(ctx context.Context, args GetDocumentArgs) (GetDocumentResult, error) {
	return fetchItem(ctx, c, itemRef{boardID: args.BoardID, collection: "documents", itemID: args.ItemID}, documentDetails)
}

// documentItemResponse mirrors the API's document item payload.
type documentItemResponse struct {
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
		Title       string `json:"title"`
		DocumentURL string `json:"documentUrl"`
	} `json:"data"`
	ParentID string `json:"parentId"`
}

// documentDetails projects the API payload onto the get result.
func documentDetails(resp documentItemResponse) GetDocumentResult {
	result := GetDocumentResult{
		ID:          resp.ID,
		Title:       resp.Data.Title,
		DocumentURL: resp.Data.DocumentURL,
		ParentID:    resp.ParentID,
		Message:     "Document retrieved successfully",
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

// buildUpdateDocumentBody assembles the PATCH body for a document update.
func buildUpdateDocumentBody(args UpdateDocumentArgs) map[string]any {
	reqBody := make(map[string]any)

	data := make(map[string]any)
	if args.Title != nil {
		data["title"] = *args.Title
	}
	if args.URL != nil {
		data["documentUrl"] = *args.URL
	}
	if len(data) > 0 {
		reqBody["data"] = data
	}

	if pos := buildPositionSection(args.X, args.Y); pos != nil {
		reqBody["position"] = pos
	}
	if args.Width != nil {
		reqBody["geometry"] = map[string]any{"width": *args.Width}
	}
	applyParentField(reqBody, args.ParentID)
	return reqBody
}

// UpdateDocument updates a document using the dedicated documents endpoint.
func (c *Client) UpdateDocument(ctx context.Context, args UpdateDocumentArgs) (UpdateDocumentResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return UpdateDocumentResult{}, err
	}
	if err := ValidateItemID(args.ItemID); err != nil {
		return UpdateDocumentResult{}, fmt.Errorf("invalid item_id: %w", err)
	}

	reqBody := buildUpdateDocumentBody(args)
	if len(reqBody) == 0 {
		return UpdateDocumentResult{
			ID:      args.ItemID,
			Message: "No changes specified",
		}, nil
	}

	ref := itemRef{boardID: args.BoardID, collection: "documents", itemID: args.ItemID}
	resp, err := patchItem[documentItemResponse](ctx, c, ref, reqBody)
	if err != nil {
		return UpdateDocumentResult{}, err
	}

	return UpdateDocumentResult{
		ID:      resp.ID,
		Title:   resp.Data.Title,
		Message: "Document updated successfully",
	}, nil
}
