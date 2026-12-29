package diagrams

import (
	"slices"
	"sort"
)

// LayoutConfig contains configuration for the layout algorithm.
type LayoutConfig struct {
	NodeWidth    float64 // Default node width
	NodeHeight   float64 // Default node height
	NodeSpacingX float64 // Horizontal spacing between nodes
	NodeSpacingY float64 // Vertical spacing between layers
	StartX       float64 // Starting X position
	StartY       float64 // Starting Y position
	Padding      float64 // Padding around subgraphs
}

// DefaultLayoutConfig returns sensible defaults.
func DefaultLayoutConfig() LayoutConfig {
	return LayoutConfig{
		NodeWidth:    180,
		NodeHeight:   70,
		NodeSpacingX: 80,
		NodeSpacingY: 120,
		StartX:       0,
		StartY:       0,
		Padding:      40,
	}
}

// Layout applies automatic layout to a diagram.
func Layout(diagram *Diagram, config LayoutConfig) {
	if len(diagram.Nodes) == 0 {
		return
	}

	// Assign layers to nodes
	layers := assignLayers(diagram)

	// Order nodes within each layer to minimize edge crossings
	orderLayers(diagram, layers)

	// Calculate positions based on layers and order
	positionNodes(diagram, layers, config)

	// Calculate diagram bounds
	calculateBounds(diagram)
}

// adjacency holds outgoing/incoming neighbor lists for a diagram's nodes.
type adjacency struct {
	outgoing map[string][]string
	incoming map[string][]string
}

// buildAdjacency constructs outgoing/incoming adjacency maps, skipping edges
// that reference unknown nodes.
func buildAdjacency(diagram *Diagram) adjacency {
	adj := adjacency{
		outgoing: make(map[string][]string),
		incoming: make(map[string][]string),
	}

	for id := range diagram.Nodes {
		adj.outgoing[id] = []string{}
		adj.incoming[id] = []string{}
	}

	for _, edge := range diagram.Edges {
		if !edgeRefersToKnownNodes(diagram, edge) {
			continue
		}
		adj.outgoing[edge.FromID] = append(adj.outgoing[edge.FromID], edge.ToID)
		adj.incoming[edge.ToID] = append(adj.incoming[edge.ToID], edge.FromID)
	}

	return adj
}

func edgeRefersToKnownNodes(diagram *Diagram, edge *Edge) bool {
	if _, ok := diagram.Nodes[edge.FromID]; !ok {
		return false
	}
	if _, ok := diagram.Nodes[edge.ToID]; !ok {
		return false
	}
	return true
}

// layerWalk follows a diagram's arrows from node to node to sort the nodes into
// layers. It leaves out each arrow that closes a loop: with that arrow, every
// node on the loop would have to come after itself.
type layerWalk struct {
	outgoing map[string][]string
	forward  map[string][]string // the arrows that close no loop, for each node seen
	onPath   map[string]bool     // the nodes between the start of the walk and here
	finished []string            // nodes in the order the walk left them
}

func (w *layerWalk) visit(id string) {
	if _, seen := w.forward[id]; seen {
		return
	}
	w.forward[id] = []string{}
	w.onPath[id] = true
	for _, next := range w.outgoing[id] {
		if !w.onPath[next] {
			w.forward[id] = append(w.forward[id], next)
			w.visit(next)
		}
	}
	w.onPath[id] = false
	w.finished = append(w.finished, id)
}

// longestPaths returns, for each node, the number of arrows on the longest way
// to it. The walk leaves a node after everything behind it, so going backward
// through the finished nodes settles each one before the nodes it points to.
func (w *layerWalk) longestPaths() map[string]int {
	layer := make(map[string]int)
	for _, id := range slices.Backward(w.finished) {
		for _, next := range w.forward[id] {
			layer[next] = max(layer[next], layer[id]+1)
		}
	}
	return layer
}

// walkStarts lists the nodes to start from: those that no arrow points to, then
// the rest, for loops that nothing leads into. Both follow the order of the
// arrows, so the same diagram always gets the same layers.
func walkStarts(edges []*Edge, incoming map[string][]string) []string {
	var first, rest []string
	for _, edge := range edges {
		if len(incoming[edge.FromID]) == 0 {
			first = append(first, edge.FromID)
		} else {
			rest = append(rest, edge.FromID)
		}
	}
	return append(first, rest...)
}

// assignLayers assigns each node to a layer using longest path. A node without
// arrows goes in the first layer.
func assignLayers(diagram *Diagram) map[int][]string {
	adj := buildAdjacency(diagram)
	walk := layerWalk{outgoing: adj.outgoing, forward: map[string][]string{}, onPath: map[string]bool{}}
	for _, id := range walkStarts(diagram.Edges, adj.incoming) {
		walk.visit(id)
	}

	nodeLayer := walk.longestPaths()
	layers := make(map[int][]string)
	for id := range diagram.Nodes {
		layers[nodeLayer[id]] = append(layers[nodeLayer[id]], id)
	}
	return layers
}

// sortedLayerNums returns layer indices in ascending order.
func sortedLayerNums(layers map[int][]string) []int {
	layerNums := make([]int, 0, len(layers))
	for l := range layers {
		layerNums = append(layerNums, l)
	}
	sort.Ints(layerNums)
	return layerNums
}

// initialBarycenter assigns each node its current position within its layer.
func initialBarycenter(layers map[int][]string, layerNums []int) map[string]float64 {
	nodePos := make(map[string]float64)
	for _, l := range layerNums {
		for i, id := range layers[l] {
			nodePos[id] = float64(i)
		}
	}
	return nodePos
}

// reorderLayer recomputes each node's barycenter as the mean of its neighbors'
// positions, sorts the layer, and snaps positions to integer indices.
func reorderLayer(layer []string, neighbors map[string][]string, nodePos map[string]float64) {
	for _, id := range layer {
		ns := neighbors[id]
		if len(ns) == 0 {
			continue
		}
		sum := 0.0
		for _, n := range ns {
			sum += nodePos[n]
		}
		nodePos[id] = sum / float64(len(ns))
	}

	sort.Slice(layer, func(a, b int) bool {
		return nodePos[layer[a]] < nodePos[layer[b]]
	})

	for j, id := range layer {
		nodePos[id] = float64(j)
	}
}

// orderLayers orders nodes within each layer to minimize crossings.
func orderLayers(diagram *Diagram, layers map[int][]string) {
	adj := buildAdjacency(diagram)
	layerNums := sortedLayerNums(layers)
	nodePos := initialBarycenter(layers, layerNums)

	const barycenterIterations = 4
	for iter := 0; iter < barycenterIterations; iter++ {
		// Forward pass: order by predecessors.
		for i := 1; i < len(layerNums); i++ {
			reorderLayer(layers[layerNums[i]], adj.incoming, nodePos)
		}
		// Backward pass: order by successors.
		for i := len(layerNums) - 2; i >= 0; i-- {
			reorderLayer(layers[layerNums[i]], adj.outgoing, nodePos)
		}
	}
}

// maxLayerSize returns the largest layer size, used to center smaller layers.
func maxLayerSize(layers map[int][]string) int {
	maxN := 0
	for _, nodes := range layers {
		if len(nodes) > maxN {
			maxN = len(nodes)
		}
	}
	return maxN
}

// positionParams bundles values reused across per-node positioning.
type positionParams struct {
	config        LayoutConfig
	isHorizontal  bool
	isReversed    bool
	layerCount    int
	maxLayerWidth int
}

func makePositionParams(diagram *Diagram, layers map[int][]string, config LayoutConfig) positionParams {
	return positionParams{
		config:        config,
		isHorizontal:  diagram.Direction == LeftToRight || diagram.Direction == RightToLeft,
		isReversed:    diagram.Direction == BottomToTop || diagram.Direction == RightToLeft,
		layerCount:    len(layers),
		maxLayerWidth: maxLayerSize(layers),
	}
}

// nodePlacement captures where a node should land within its layer.
type nodePlacement struct {
	layerIndex int
	nodeIndex  int
	layerSize  int
}

// placeNode writes X/Y/Width/Height onto a single node.
func placeNode(node *Node, np nodePlacement, p positionParams) {
	node.Width = p.config.NodeWidth
	node.Height = p.config.NodeHeight

	layerWidth := float64(np.layerSize) * (p.config.NodeWidth + p.config.NodeSpacingX)
	maxWidth := float64(p.maxLayerWidth) * (p.config.NodeWidth + p.config.NodeSpacingX)
	offset := (maxWidth - layerWidth) / 2

	li := float64(np.layerIndex)
	ni := float64(np.nodeIndex)

	if p.isHorizontal {
		node.X = p.config.StartX + li*(p.config.NodeWidth+p.config.NodeSpacingY)
		node.Y = p.config.StartY + offset + ni*(p.config.NodeHeight+p.config.NodeSpacingX)
		return
	}
	node.X = p.config.StartX + offset + ni*(p.config.NodeWidth+p.config.NodeSpacingX)
	node.Y = p.config.StartY + li*(p.config.NodeHeight+p.config.NodeSpacingY)
}

// effectiveLayerIndex flips the layer order when the diagram direction is
// reversed (BottomToTop / RightToLeft).
func effectiveLayerIndex(rawLayer int, p positionParams) int {
	if p.isReversed {
		return p.layerCount - 1 - rawLayer
	}
	return rawLayer
}

// positionLayer places every node in a single layer.
func positionLayer(diagram *Diagram, layerKey int, nodes []string, p positionParams) {
	layerIndex := effectiveLayerIndex(layerKey, p)
	for i, nodeID := range nodes {
		node := diagram.Nodes[nodeID]
		if node == nil {
			continue
		}
		placeNode(node, nodePlacement{
			layerIndex: layerIndex,
			nodeIndex:  i,
			layerSize:  len(nodes),
		}, p)
	}
}

// positionNodes calculates actual x,y positions for nodes.
func positionNodes(diagram *Diagram, layers map[int][]string, config LayoutConfig) {
	layerNums := sortedLayerNums(layers)
	p := makePositionParams(diagram, layers, config)
	for _, l := range layerNums {
		positionLayer(diagram, l, layers[l], p)
	}
}

// calculateBounds calculates the overall diagram bounds.
func calculateBounds(diagram *Diagram) {
	if len(diagram.Nodes) == 0 {
		return
	}

	minX, minY := float64(1e9), float64(1e9)
	maxX, maxY := float64(-1e9), float64(-1e9)

	for _, node := range diagram.Nodes {
		if node.X < minX {
			minX = node.X
		}
		if node.Y < minY {
			minY = node.Y
		}
		if node.X+node.Width > maxX {
			maxX = node.X + node.Width
		}
		if node.Y+node.Height > maxY {
			maxY = node.Y + node.Height
		}
	}

	diagram.Width = maxX - minX
	diagram.Height = maxY - minY
}
