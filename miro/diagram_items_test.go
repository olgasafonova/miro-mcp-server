package miro

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// How a generated diagram ends up on the board when it is offset, styled or
// partly refused.

// refusing answers 400 for paths with the given suffix and creates the rest.
func refusing(suffix string) func(sentRequest) (int, string) {
	return func(r sentRequest) (int, string) {
		if suffix != "" && strings.HasSuffix(r.path, suffix) {
			return http.StatusBadRequest, `{"message":"refused"}`
		}
		return http.StatusOK, `{"id":"1"}`
	}
}

func generate(t *testing.T, args GenerateDiagramArgs, answer func(sentRequest) (int, string)) (GenerateDiagramResult, []sentRequest) {
	t.Helper()
	c, fake := newFakeMiro(t, answer)
	args.BoardID = "b1"
	got, err := c.GenerateDiagram(context.Background(), args)
	if err != nil {
		t.Fatal(err)
	}
	return got, fake.requests()
}

func TestGenerateDiagram_MovesSequenceDiagrams(t *testing.T) {
	const code = "sequenceDiagram\nA->>B: hello"
	_, atOrigin := generate(t, GenerateDiagramArgs{Diagram: code}, refusing(""))
	_, moved := generate(t, GenerateDiagramArgs{Diagram: code, StartX: 1000, StartY: 500}, refusing(""))

	if len(atOrigin) != len(moved) || len(moved) == 0 {
		t.Fatalf("sent %d requests at the origin and %d when moved", len(atOrigin), len(moved))
	}
	for i, r := range moved {
		if !strings.HasSuffix(r.path, "/shapes") {
			continue
		}
		dx := dig(r.body, "position.x").(float64) - dig(atOrigin[i].body, "position.x").(float64)
		if dx != 1000 {
			t.Errorf("shape %d moved %v to the right, want 1000", i, dx)
		}
	}
}

const twoTeams = "flowchart TD\nsubgraph one\nA --> B\nend\nB --> C"

func TestGenerateDiagram_DrawsSubgraphsAsFrames(t *testing.T) {
	got, _ := generate(t, GenerateDiagramArgs{Diagram: twoTeams}, refusing(""))

	if got.FramesCreated != 1 || !strings.Contains(got.Message, "1 frames") {
		t.Errorf("got %d frames and message %q, want 1", got.FramesCreated, got.Message)
	}
}

func TestGenerateDiagram_CarriesOnWithoutARefusedFrame(t *testing.T) {
	got, _ := generate(t, GenerateDiagramArgs{Diagram: twoTeams}, refusing("/frames"))

	if got.FramesCreated != 0 || got.NodesCreated != 3 {
		t.Errorf("got %d frames and %d nodes, want 0 and 3", got.FramesCreated, got.NodesCreated)
	}
}

func TestGenerateDiagram_StencilsKeepTheirColors(t *testing.T) {
	_, sent := generate(t, GenerateDiagramArgs{Diagram: "flowchart TD\nA --> B", UseStencils: true}, refusing(""))

	if got := dig(sent[0].body, "data.shape"); got != "flow_chart_process" {
		t.Errorf("shape is %v, want flow_chart_process", got)
	}
	if dig(sent[0].body, "style.borderColor") == nil {
		t.Errorf("the stencil lost its border color: %v", sent[0].body)
	}
}

func TestGenerateDiagram_OneItemIsNotAGroup(t *testing.T) {
	got, sent := generate(t, GenerateDiagramArgs{Diagram: "flowchart TD\nA[Alone]", OutputMode: "grouped"}, refusing(""))

	if len(sent) != 1 || !strings.Contains(got.Message, "too few items to group") {
		t.Errorf("sent %d requests with message %q; want the shape only", len(sent), got.Message)
	}
}

func TestGenerateDiagram_ReportsARefusedOuterFrame(t *testing.T) {
	got, _ := generate(t, GenerateDiagramArgs{Diagram: "flowchart TD\nA --> B", OutputMode: "framed"}, refusing("/frames"))

	if got.NodesCreated != 2 || !strings.Contains(got.Message, "framing failed") {
		t.Errorf("got %d nodes with message %q; want 2 and the failure named", got.NodesCreated, got.Message)
	}
}
