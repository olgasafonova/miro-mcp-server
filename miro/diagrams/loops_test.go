package diagrams

import (
	"maps"
	"testing"
	"time"
)

// Flowcharts whose arrows lead back to an earlier node. Each node still needs
// one place, so the arrow that closes the loop must not move its target.

// layersOf lays out a Mermaid flowchart and returns the layer each node landed
// in. It gives up after a few seconds: a loop once kept the layout running for
// ever.
func layersOf(t *testing.T, code string) map[string]int {
	t.Helper()
	d, err := ParseMermaid(code)
	if err != nil {
		t.Fatal(err)
	}
	config := DefaultLayoutConfig()
	done := make(chan struct{})
	go func() {
		Layout(d, config)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the layout did not finish")
	}

	layers := make(map[string]int)
	for id, node := range d.Nodes {
		layers[id] = int(node.Y / (config.NodeHeight + config.NodeSpacingY))
	}
	return layers
}

func TestLayout_FlowchartsWithLoops(t *testing.T) {
	tests := []struct {
		name, code string
		want       map[string]int
	}{
		{"a retry", "flowchart TB\nLogin --> Check\nCheck -->|no| Login\nCheck -->|yes| Home",
			map[string]int{"Login": 0, "Check": 1, "Home": 2}},
		{"a loop after the start", "flowchart TB\nStart --> A\nA --> B\nB --> C\nC --> A",
			map[string]int{"Start": 0, "A": 1, "B": 2, "C": 3}},
		{"nothing but a loop", "flowchart TB\nA --> B\nB --> C\nC --> A",
			map[string]int{"A": 0, "B": 1, "C": 2}},
		{"a node that points to itself", "flowchart TB\nA --> A\nA --> B",
			map[string]int{"A": 0, "B": 1}},
		{"two loops that share a node", "flowchart TB\nA --> B\nB --> A\nB --> C\nC --> B",
			map[string]int{"A": 0, "B": 1, "C": 2}},
		{"a loop next to a separate chart", "flowchart TB\nA --> B\nB --> A\nX --> Y",
			map[string]int{"A": 0, "B": 1, "X": 0, "Y": 1}},
		{"a loop with two ways in", "flowchart TB\nP --> X\nQ --> Y\nX --> Y\nY --> X",
			map[string]int{"P": 0, "Q": 0, "X": 1, "Y": 2}},
		{"no loop, a short and a long way", "flowchart TB\nA --> D\nA --> B\nB --> C\nC --> D",
			map[string]int{"A": 0, "B": 1, "C": 2, "D": 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Go visits maps in random order, so a layout that depends on it
			// shows up within a few tries.
			for range 20 {
				if got := layersOf(t, tt.code); !maps.Equal(got, tt.want) {
					t.Fatalf("layers = %v, want %v", got, tt.want)
				}
			}
		})
	}
}
