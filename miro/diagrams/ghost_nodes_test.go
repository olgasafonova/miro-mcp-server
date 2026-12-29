package diagrams

import "testing"

func TestConvertToMiro_NoFrameForASubgraphWithoutKnownNodes(t *testing.T) {
	diagram := NewDiagram(TypeFlowchart)
	diagram.SubGraphs = map[string]*SubGraph{"s": {ID: "s", Label: "Ghosts", NodeIDs: []string{"nobody"}}}

	if frames := ConvertToMiro(diagram).Frames; len(frames) != 0 {
		t.Errorf("drew %d frames around nodes that do not exist", len(frames))
	}
}
