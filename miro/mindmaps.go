package miro

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// =============================================================================
// Mindmap Operations
// =============================================================================

// shouldSendMindmapPosition reports whether the request body should include
// an explicit position block. Root nodes (no parent) always carry position;
// child nodes only when X or Y is non-zero, to override default stacking.
func shouldSendMindmapPosition(args CreateMindmapNodeArgs) bool {
	if args.ParentID == "" {
		return true
	}
	return args.X != 0 || args.Y != 0
}

// validateCreateMindmapNodeArgs checks the board ID and required content.
func validateCreateMindmapNodeArgs(args CreateMindmapNodeArgs) error {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return err
	}
	if args.Content == "" {
		return fmt.Errorf("content is required")
	}
	if _, err := normalizeMindmapDirection(args); err != nil {
		return err
	}
	return ValidateContent(args.Content)
}

// mindmapDirections maps each accepted direction value to the one Miro uses.
// left and right are the horizontal-layout names for start and end.
var mindmapDirections = map[string]string{
	"start": "start",
	"left":  "start",
	"end":   "end",
	"right": "end",
}

// normalizeMindmapDirection returns the Miro direction (start or end) for the
// requested side, or "" when none was requested. A root has no side, so a
// direction needs a parent.
func normalizeMindmapDirection(args CreateMindmapNodeArgs) (string, error) {
	if args.Direction == "" {
		return "", nil
	}
	direction, ok := mindmapDirections[strings.ToLower(args.Direction)]
	if !ok {
		return "", fmt.Errorf("invalid direction %q: use left/start or right/end", args.Direction)
	}
	if args.ParentID == "" {
		return "", fmt.Errorf("direction requires parent_id: a root node has no side")
	}
	return direction, nil
}

// mindmapDirectionMessage tells the caller when Miro did not apply the
// requested side, as it does when x and y put the node on the other one.
func mindmapDirectionMessage(requested, reported string) string {
	if requested == "" || requested == reported {
		return ""
	}
	if reported == "" {
		reported = "none"
	}
	return fmt.Sprintf(". WARNING: requested direction '%s' but Miro reported '%s'", requested, reported)
}

// createdMindmapDirection returns the side a new node got, and a warning when
// that is not the requested one. Miro's create response leaves the side out,
// while a read right after it has it (checked live 29-12-2026), so a requested
// side is read back. The node exists by then: a failed read goes into the
// warning, because an error would invite the caller to create the node again.
func (c *Client) createdMindmapDirection(ctx context.Context, boardID string, node mindmapNodeResponse, requested string) (string, string) {
	reported := node.Data.Direction
	if requested != "" && reported == "" {
		read, err := c.GetMindmapNode(ctx, GetMindmapNodeArgs{BoardID: boardID, NodeID: node.ID})
		if err != nil {
			return "", fmt.Sprintf(". WARNING: the node was created, but its side could not be read back: %v", err)
		}
		reported = read.Direction
	}
	return reported, mindmapDirectionMessage(requested, reported)
}

// buildCreateMindmapNodeBody assembles the request body with the nested
// structure the v2-experimental mindmap API expects
// (data.nodeView.data.content).
func buildCreateMindmapNodeBody(args CreateMindmapNodeArgs) map[string]interface{} {
	nodeView := map[string]interface{}{
		"data": map[string]interface{}{
			"content": args.Content,
		},
	}

	// Set node view type (text or bubble)
	if args.NodeView != "" {
		nodeView["type"] = args.NodeView
	}

	data := map[string]interface{}{"nodeView": nodeView}
	// Validation has already run, so the error is always nil here.
	if direction, _ := normalizeMindmapDirection(args); direction != "" {
		data["direction"] = direction
	}
	reqBody := map[string]interface{}{"data": data}

	// Parent is sent for child nodes; root nodes have no parent.
	if args.ParentID != "" {
		reqBody["parent"] = map[string]interface{}{
			"id": args.ParentID,
		}
	}

	// Position is sent whenever explicit coordinates are supplied. Root nodes
	// always need it (default 0,0 if neither x nor y is given). For child nodes
	// it's optional: when supplied, it overrides the API's default
	// placement-on-top-of-parent so siblings don't all stack at the same point.
	if shouldSendMindmapPosition(args) {
		reqBody["position"] = map[string]interface{}{
			"x":      args.X,
			"y":      args.Y,
			"origin": "center",
		}
	}
	return reqBody
}

// CreateMindmapNode creates a mindmap node on a board.
func (c *Client) CreateMindmapNode(ctx context.Context, args CreateMindmapNodeArgs) (CreateMindmapNodeResult, error) {
	if err := validateCreateMindmapNodeArgs(args); err != nil {
		return CreateMindmapNodeResult{}, err
	}

	reqBody := buildCreateMindmapNodeBody(args)
	respBody, err := c.requestExperimental(ctx, http.MethodPost, "/boards/"+args.BoardID+"/mindmap_nodes", reqBody)
	if err != nil {
		return CreateMindmapNodeResult{}, err
	}

	var node mindmapNodeResponse
	if err := json.Unmarshal(respBody, &node); err != nil {
		return CreateMindmapNodeResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	// Extract content from response (may have HTML tags added by API)
	content := node.Data.NodeView.Data.Content
	if content == "" {
		content = args.Content // fallback to input if response content is empty
	}

	// Validation has already run, so the error is always nil here.
	requested, _ := normalizeMindmapDirection(args)
	direction, warning := c.createdMindmapDirection(ctx, args.BoardID, node, requested)
	result := CreateMindmapNodeResult{
		ID:        node.ID,
		ItemURL:   BuildItemURL(args.BoardID, node.ID),
		Content:   content,
		Direction: direction,
		Message:   fmt.Sprintf("Created mindmap node '%s'", truncate(args.Content, 30)) + warning,
	}
	if node.Parent != nil {
		result.ParentID = node.Parent.ID
	}

	return result, nil
}

// GetMindmapNode retrieves a specific mindmap node.
func (c *Client) GetMindmapNode(ctx context.Context, args GetMindmapNodeArgs) (GetMindmapNodeResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return GetMindmapNodeResult{}, err
	}
	if args.NodeID == "" {
		return GetMindmapNodeResult{}, fmt.Errorf("node_id is required")
	}

	path := fmt.Sprintf("/boards/%s/mindmap_nodes/%s", args.BoardID, args.NodeID)
	respBody, err := c.requestExperimental(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetMindmapNodeResult{}, err
	}

	var node mindmapNodeResponse
	if err := json.Unmarshal(respBody, &node); err != nil {
		return GetMindmapNodeResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	return mindmapNodeDetails(node), nil
}

// mindmapNodeResponse mirrors the API's mindmap node payload.
type mindmapNodeResponse struct {
	ID       string `json:"id"`
	Position *struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	} `json:"position"`
	Data struct {
		IsRoot    bool   `json:"isRoot"`
		Direction string `json:"direction"`
		NodeView  struct {
			Type string `json:"type"`
			Data struct {
				Content string `json:"content"`
			} `json:"data"`
		} `json:"nodeView"`
	} `json:"data"`
	Parent *struct {
		ID string `json:"id"`
	} `json:"parent"`
	Children []struct {
		ID string `json:"id"`
	} `json:"children"`
	CreatedAt  string `json:"createdAt"`
	ModifiedAt string `json:"modifiedAt"`
}

// mindmapNodeDetails projects the API payload onto the get result.
func mindmapNodeDetails(node mindmapNodeResponse) GetMindmapNodeResult {
	result := GetMindmapNodeResult{
		ID:         node.ID,
		Content:    node.Data.NodeView.Data.Content,
		NodeView:   node.Data.NodeView.Type,
		IsRoot:     node.Data.IsRoot,
		Direction:  node.Data.Direction,
		CreatedAt:  node.CreatedAt,
		ModifiedAt: node.ModifiedAt,
		Message:    fmt.Sprintf("Retrieved mindmap node '%s'", truncate(node.Data.NodeView.Data.Content, 30)),
	}
	if node.Position != nil {
		result.X = node.Position.X
		result.Y = node.Position.Y
	}
	if node.Parent != nil {
		result.ParentID = node.Parent.ID
	}
	if len(node.Children) > 0 {
		result.ChildIDs = make([]string, len(node.Children))
		for i, child := range node.Children {
			result.ChildIDs[i] = child.ID
		}
	}
	return result
}

// ListMindmapNodes retrieves all mindmap nodes on a board.
func (c *Client) ListMindmapNodes(ctx context.Context, args ListMindmapNodesArgs) (ListMindmapNodesResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return ListMindmapNodesResult{}, err
	}

	// mindmap_nodes enforces the same [10, 50] page-size window as the items
	// endpoint (verified live 18-09-2026: limit=9 answers "Minimum page size
	// is 10", limit=51 and limit=100 answer "Maximum page size is 50"), so it
	// shares that clamp rather than defining an identical one.
	limit := clampFrameItemsLimit(args.Limit)

	path := fmt.Sprintf("/boards/%s/mindmap_nodes?limit=%d", args.BoardID, limit)
	if args.Cursor != "" {
		path += "&cursor=" + args.Cursor
	}

	respBody, err := c.requestExperimental(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListMindmapNodesResult{}, err
	}

	var resp struct {
		Data   []json.RawMessage `json:"data"`
		Cursor string            `json:"cursor,omitempty"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return ListMindmapNodesResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	nodes := parseMindmapNodeSummaries(resp.Data)

	return ListMindmapNodesResult{
		Nodes:   nodes,
		Count:   len(nodes),
		HasMore: resp.Cursor != "",
		Cursor:  resp.Cursor,
		Message: fmt.Sprintf("Found %d mindmap nodes", len(nodes)),
	}, nil
}

// parseMindmapNodeSummaries converts raw list entries into summaries,
// skipping entries that fail to parse.
func parseMindmapNodeSummaries(entries []json.RawMessage) []MindmapNodeSummary {
	nodes := make([]MindmapNodeSummary, 0, len(entries))
	for _, raw := range entries {
		var node mindmapNodeResponse
		if err := json.Unmarshal(raw, &node); err != nil {
			continue
		}

		summary := MindmapNodeSummary{
			ID:        node.ID,
			Content:   node.Data.NodeView.Data.Content,
			IsRoot:    node.Data.IsRoot,
			Direction: node.Data.Direction,
		}
		if node.Parent != nil {
			summary.ParentID = node.Parent.ID
		}
		nodes = append(nodes, summary)
	}
	return nodes
}

// DeleteMindmapNode removes a mindmap node.
func (c *Client) DeleteMindmapNode(ctx context.Context, args DeleteMindmapNodeArgs) (DeleteMindmapNodeResult, error) {
	if err := ValidateBoardID(args.BoardID); err != nil {
		return DeleteMindmapNodeResult{}, err
	}
	if args.NodeID == "" {
		return DeleteMindmapNodeResult{}, fmt.Errorf("node_id is required")
	}

	// Dry-run mode: return preview without deleting
	if args.DryRun {
		return DeleteMindmapNodeResult{
			Success: true,
			ID:      args.NodeID,
			Message: "[DRY RUN] Would delete mindmap node " + args.NodeID + " from board " + args.BoardID,
		}, nil
	}

	path := fmt.Sprintf("/boards/%s/mindmap_nodes/%s", args.BoardID, args.NodeID)
	_, err := c.requestExperimental(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return DeleteMindmapNodeResult{
			Success: false,
			ID:      args.NodeID,
			Message: fmt.Sprintf("Failed to delete mindmap node: %v", err),
		}, err
	}

	// Invalidate items cache
	c.cache.InvalidatePrefix("items:" + args.BoardID)

	return DeleteMindmapNodeResult{
		Success: true,
		ID:      args.NodeID,
		Message: "Mindmap node deleted successfully",
	}, nil
}
