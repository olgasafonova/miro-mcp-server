package diagrams

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Inputs that are legal but unusual, or that a caller can build by hand:
// edges to nodes that don't exist, stray keywords, empty diagrams.

// diagramOf builds a flowchart from node IDs and from/to pairs. The pairs may
// name nodes that aren't in the list.
func diagramOf(nodes []string, edges ...[2]string) *Diagram {
	d := NewDiagram(TypeFlowchart)
	for _, id := range nodes {
		d.AddNode(&Node{ID: id, Label: id})
	}
	for _, e := range edges {
		d.AddEdge(&Edge{ID: e[0] + "_" + e[1], FromID: e[0], ToID: e[1]})
	}
	return d
}

func TestStencilShapes_NameAndPalettePerNodeShape(t *testing.T) {
	const unknown = NodeShape("star")
	tests := []struct {
		shape               NodeShape
		name, color, border string
	}{
		{ShapeDiamond, "flow_chart_decision", "#FFF9C4", "#FFC107"},
		{ShapeRectangle, "flow_chart_process", "#BBDEFB", "#2196F3"},
		{ShapeCylinder, "flow_chart_database", "#B3E5FC", "#00BCD4"},
		{unknown, "flow_chart_process", "#E3F2FD", "#1976D2"},
	}
	for _, tt := range tests {
		t.Run(tt.name+tt.color, func(t *testing.T) {
			got := buildFlowchartShape(&Node{Label: "n", Shape: tt.shape, X: 10, Y: 20, Width: 100, Height: 40}, true)

			want := MiroShape{
				Shape: tt.name, Content: "n", X: 60, Y: 40, Width: 100, Height: 40,
				Color: tt.color, BorderColor: tt.border, IsStencil: true,
			}
			if got != want {
				t.Errorf("got %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestConverters_SkipEdgesToUnknownNodes(t *testing.T) {
	flow := diagramOf([]string{"A", "B"}, [2]string{"A", "B"}, [2]string{"A", "ghost"}, [2]string{"ghost", "B"})
	if got := len(convertFlowchartToMiroWithOptions(flow, false).Connectors); got != 1 {
		t.Errorf("flowchart: %d connectors, want 1", got)
	}

	out := &MiroOutput{}
	appendSequenceMessages(out, []*Edge{{FromID: "A", ToID: "B"}, {FromID: "A", ToID: "ghost"}}, map[string]float64{"A": 0, "B": 100})
	if len(out.Connectors) != 1 || len(out.Shapes) != 2 {
		t.Errorf("sequence: %d connectors and %d anchors, want 1 and 2", len(out.Connectors), len(out.Shapes))
	}
}

func TestLayout_IgnoresEdgesToUnknownNodes(t *testing.T) {
	d := diagramOf([]string{"A", "B"}, [2]string{"A", "B"}, [2]string{"A", "ghost"}, [2]string{"ghost", "B"})

	adj := buildAdjacency(d)
	if !slices.Equal(adj.outgoing["A"], []string{"B"}) || !slices.Equal(adj.incoming["B"], []string{"A"}) {
		t.Errorf("layout adjacency kept an unknown node: %+v", adj)
	}
	if order := d.GetNodeOrder(); !slices.Equal(order, []string{"A", "B"}) {
		t.Errorf("order = %v, want [A B]", order)
	}
}

func TestGetNodeOrder_AppendsNodesOnACycle(t *testing.T) {
	d := diagramOf([]string{"start", "x", "y"}, [2]string{"start", "x"}, [2]string{"x", "y"}, [2]string{"y", "x"})

	order := d.GetNodeOrder()

	if len(order) != 3 || order[0] != "start" {
		t.Errorf("order = %v, want start first, then x and y", order)
	}
}

func TestLayout_EmptyDiagramStaysEmpty(t *testing.T) {
	d := NewDiagram(TypeFlowchart)
	Layout(d, DefaultLayoutConfig())
	calculateBounds(d)
	if d.Width != 0 || d.Height != 0 {
		t.Errorf("size = %vx%v, want 0x0", d.Width, d.Height)
	}
	if roots := findRoots(d, nil); len(roots) != 0 {
		t.Errorf("roots = %v, want none", roots)
	}
}

func TestFindRoots_PicksOneNodeWhenAllHaveIncomingEdges(t *testing.T) {
	d := diagramOf([]string{"A", "B"}, [2]string{"A", "B"}, [2]string{"B", "A"})
	if roots := findRoots(d, buildAdjacency(d).incoming); len(roots) != 1 {
		t.Errorf("roots = %v, want exactly one", roots)
	}
}

func TestLayout_ReversedDirectionPutsTheRootLast(t *testing.T) {
	d := diagramOf([]string{"A", "B"}, [2]string{"A", "B"})
	d.Direction = BottomToTop

	Layout(d, DefaultLayoutConfig())

	if d.Nodes["A"].Y <= d.Nodes["B"].Y {
		t.Errorf("A.Y = %v, B.Y = %v: in a bottom-to-top chart A belongs below B", d.Nodes["A"].Y, d.Nodes["B"].Y)
	}
}

func TestLayoutHelpers_TolerateNodesTheyDontKnow(t *testing.T) {
	d := diagramOf([]string{"A"})

	if layers := groupByLayer(d, map[string]int{}); !slices.Equal(layers[0], []string{"A"}) {
		t.Errorf("a node without a layer should land in layer 0, got %v", layers)
	}

	positionLayer(d, 0, []string{"ghost", "A"}, makePositionParams(d, map[int][]string{0: {"ghost", "A"}}, DefaultLayoutConfig()))
	if d.Nodes["A"].Width == 0 {
		t.Error("A was not placed after an unknown node in the same layer")
	}

	pos := map[string]float64{"lonely": 3}
	reorderLayer([]string{"lonely"}, map[string][]string{}, pos)
	if pos["lonely"] != 0 {
		t.Errorf("position = %v, want 0 after the layer is renumbered", pos["lonely"])
	}
}

func TestValidateDiagramInput_Limits(t *testing.T) {
	tests := []struct {
		name, input string
		want        any // the error, or nil
	}{
		{"too large", strings.Repeat("a", MaxDiagramInputSize+1), ErrInputTooLarge},
		{"blank", " \n ", ErrEmptyDiagram},
		{"too many lines", "flowchart TB" + strings.Repeat("\nA", MaxDiagramLines), ErrTooManyLinesError(MaxDiagramLines + 1)},
		{"line too long", "flowchart TB\n" + strings.Repeat("a", MaxLineLength+1), ErrLineTooLongError(2, MaxLineLength+1)},
		{"only comments", "%% nothing here", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidateDiagramInput(tt.input); fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMermaidParser_RejectsInvalidInputItself(t *testing.T) {
	if _, err := NewMermaidParser().Parse(""); !errors.Is(err, ErrEmptyDiagram) {
		t.Errorf("got %v, want ErrEmptyDiagram", err)
	}
}

func TestMermaidParser_SkipsWhatItCannotRead(t *testing.T) {
	d, err := ParseMermaid(strings.Join([]string{
		"flowchart TB",
		"end", // closes nothing
		"subgraph one [Team One]",
		"A --> B",
		"end",
		"???",             // not a node
		"B --> ??? --> C", // unreadable step in a chain
		"--> D",           // nothing before the arrow
		"C -->|open E",    // label never closed
	}, "\n"))
	if err != nil {
		t.Fatal(err)
	}

	if got := d.SubGraphs["one"].Label; got != "Team One" {
		t.Errorf("subgraph label = %q, want %q", got, "Team One")
	}
	for _, id := range []string{"A", "B", "C", "D"} {
		if d.Nodes[id] == nil {
			t.Errorf("node %s is missing", id)
		}
	}
	if len(d.Nodes) != 4 {
		t.Errorf("%d nodes, want 4", len(d.Nodes))
	}
}

func TestExtractNode_EmptyText(t *testing.T) {
	if id, label, _ := NewMermaidParser().extractNode("  "); id != "" || label != "" {
		t.Errorf("got %q %q, want nothing", id, label)
	}
}

func TestSequenceParser_ParticipantsWithoutMessages(t *testing.T) {
	d, err := ParseSequence("sequenceDiagram\nparticipant A\nparticipant B")
	if err != nil {
		t.Fatal(err)
	}
	if want := startY + participantHeight + 50; d.Height != want {
		t.Errorf("height = %v, want %v", d.Height, want)
	}
}

func TestSequenceParser_NeedsAParticipant(t *testing.T) {
	if _, err := ParseSequence("sequenceDiagram"); err == nil || !strings.Contains(err.Error(), "no participants") {
		t.Errorf("got %v, want a no-participants error", err)
	}
}

func TestSequenceArrows_StyleAndCaps(t *testing.T) {
	tests := []struct {
		arrow, style string
		line         EdgeStyle
		end          ArrowType
	}{
		{"->>", "sync", EdgeSolid, ArrowNormal},
		{"-->>", "async", EdgeDotted, ArrowNormal},
		{"-)", "async_open", EdgeDotted, ArrowNormal},
		{"--x", "cross", EdgeSolid, ArrowCross},
		{"~~", "", EdgeSolid, ArrowNormal},
	}
	for _, tt := range tests {
		t.Run(tt.arrow, func(t *testing.T) {
			style := messageStyleForArrow(tt.arrow)
			edge := &Edge{}
			applyArrowStyleForMessage(edge, Message{Style: style})
			if style != tt.style {
				t.Errorf("got style %q, want %q", style, tt.style)
			}
			if edge.Style != tt.line || edge.EndCap != tt.end {
				t.Errorf("got line %v, end %v; want %v, %v", edge.Style, edge.EndCap, tt.line, tt.end)
			}
		})
	}
}
