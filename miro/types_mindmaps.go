package miro

// =============================================================================
// Mindmap Types
// =============================================================================

// MindmapNode represents a node in a mindmap.
type MindmapNode struct {
	ItemBase
	Data MindmapNodeData `json:"data"`
}

// MindmapNodeData contains mindmap node specific data.
type MindmapNodeData struct {
	NodeView string `json:"nodeView,omitempty"` // "text" or "bubble"
}

// =============================================================================
// Create Mindmap Node
// =============================================================================

// CreateMindmapNodeArgs contains parameters for creating a mindmap node.
type CreateMindmapNodeArgs struct {
	BoardID  string  `json:"board_id" jsonschema:"Board ID"`
	Content  string  `json:"content" jsonschema:"Text content of the node"`
	ParentID string  `json:"parent_id,omitempty" jsonschema:"ID of the parent node (omit for root node)"`
	NodeView string  `json:"node_view,omitempty" jsonschema:"Node style: text (default). Other values may be rejected by the API."`
	X        float64 `json:"x,omitempty" jsonschema:"X position. Required for root nodes. For child nodes, supply x/y to override the API's default placement-on-top-of-parent and avoid overlap when creating multiple siblings."`
	Y        float64 `json:"y,omitempty" jsonschema:"Y position. Required for root nodes. For child nodes, supply x/y to override the API's default placement."`

	Direction string `json:"direction,omitempty" jsonschema:"Side of the root a direct child of the root grows on: left or start (left, or top in a vertical map), right or end (right, or bottom). Omit for Miro's default. Needs parent_id. Deeper nodes follow their branch's side. A position (x, y) on the other side wins."`
}

// CreateMindmapNodeResult contains the created mindmap node.
type CreateMindmapNodeResult struct {
	ID       string `json:"id"`
	ItemURL  string `json:"item_url,omitempty"`
	Content  string `json:"content"`
	ParentID string `json:"parent_id,omitempty"`
	// Direction is the side Miro reports (start or end), not the one requested.
	// It is empty when no side was requested: Miro's create response has none.
	Direction string `json:"direction,omitempty"`
	Message   string `json:"message"`
}

// =============================================================================
// Get Mindmap Node
// =============================================================================

// GetMindmapNodeArgs contains parameters for getting a mindmap node.
type GetMindmapNodeArgs struct {
	BoardID string `json:"board_id" jsonschema:"Board ID"`
	NodeID  string `json:"node_id" jsonschema:"Mindmap node ID to retrieve"`
}

// GetMindmapNodeResult contains the mindmap node details.
type GetMindmapNodeResult struct {
	ID         string   `json:"id"`
	Content    string   `json:"content"`
	NodeView   string   `json:"node_view,omitempty"`
	IsRoot     bool     `json:"is_root"`
	Direction  string   `json:"direction,omitempty"`
	ParentID   string   `json:"parent_id,omitempty"`
	ChildIDs   []string `json:"child_ids,omitempty"`
	X          float64  `json:"x"`
	Y          float64  `json:"y"`
	CreatedAt  string   `json:"created_at,omitempty"`
	ModifiedAt string   `json:"modified_at,omitempty"`
	Message    string   `json:"message"`
}

// =============================================================================
// List Mindmap Nodes
// =============================================================================

// ListMindmapNodesArgs contains parameters for listing mindmap nodes.
type ListMindmapNodesArgs struct {
	BoardID string `json:"board_id" jsonschema:"Board ID"`
	Limit   int    `json:"limit,omitempty" jsonschema:"Max nodes to return, 10-50 (default 50). Miro rejects anything outside that window"`
	Cursor  string `json:"cursor,omitempty" jsonschema:"Pagination cursor"`
}

// MindmapNodeSummary is a brief summary of a mindmap node.
type MindmapNodeSummary struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	IsRoot   bool   `json:"is_root"`
	ParentID string `json:"parent_id,omitempty"`

	Direction string `json:"direction,omitempty"`
}

// ListMindmapNodesResult contains the list of mindmap nodes.
type ListMindmapNodesResult struct {
	Nodes   []MindmapNodeSummary `json:"nodes"`
	Count   int                  `json:"count"`
	HasMore bool                 `json:"has_more"`
	Cursor  string               `json:"cursor,omitempty"`
	Message string               `json:"message"`
}

// =============================================================================
// Delete Mindmap Node
// =============================================================================

// DeleteMindmapNodeArgs contains parameters for deleting a mindmap node.
type DeleteMindmapNodeArgs struct {
	BoardID string `json:"board_id" jsonschema:"Board ID"`
	NodeID  string `json:"node_id" jsonschema:"Mindmap node ID to delete"`
	DryRun  bool   `json:"dry_run,omitempty" jsonschema:"If true, returns preview without deleting"`
}

// DeleteMindmapNodeResult confirms the deletion.
type DeleteMindmapNodeResult struct {
	Success bool   `json:"success"`
	ID      string `json:"id"`
	Message string `json:"message"`
}
