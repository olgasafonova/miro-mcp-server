package miro

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// directionNodeWire builds a child node whose data reports the given direction.
func directionNodeWire(direction string) map[string]interface{} {
	node := mindmapNodeWire("n1", "Branch", false, "root1")
	if direction != "" {
		node["data"].(map[string]interface{})["direction"] = direction
	}
	return node
}

// directionClient records the POST body in got. As Miro does (checked live
// 29-12-2026), it answers a create without a direction and a read with the one
// the node has.
func directionClient(t *testing.T, kept string, got *map[string]interface{}) *Client {
	t.Helper()
	return newMindmapTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, directionNodeWire(kept))
			return
		}
		if err := json.NewDecoder(r.Body).Decode(got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		writeJSON(w, directionNodeWire(""))
	})
}

// sentDirection returns data.direction from a recorded create body, and
// whether it was present.
func sentDirection(body map[string]interface{}) (interface{}, bool) {
	data, _ := body["data"].(map[string]interface{})
	value, present := data["direction"]
	return value, present
}

func createWithDirection(c *Client, parent, direction string) (CreateMindmapNodeResult, error) {
	return c.CreateMindmapNode(context.Background(), CreateMindmapNodeArgs{
		BoardID: "board123", Content: "Branch", ParentID: parent, Direction: direction,
	})
}

func TestCreateMindmapNode_SendsDirection(t *testing.T) {
	cases := []struct{ requested, sent string }{
		{"left", "start"},
		{"right", "end"},
		{"start", "start"},
		{"END", "end"},
	}
	for _, tc := range cases {
		t.Run(tc.requested, func(t *testing.T) {
			var body map[string]interface{}
			result, err := createWithDirection(directionClient(t, tc.sent, &body), "root1", tc.requested)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			sent, _ := sentDirection(body)
			checkMindmapField(t, "data.direction", sent, interface{}(tc.sent))
			checkMindmapField(t, "Direction", result.Direction, tc.sent)
			checkMindmapField(t, "warning", strings.Contains(result.Message, "WARNING"), false)
		})
	}
}

func TestCreateMindmapNode_OmitsDirectionByDefault(t *testing.T) {
	var body map[string]interface{}
	result, err := createWithDirection(directionClient(t, "end", &body), "root1", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, present := sentDirection(body)
	checkMindmapField(t, "data.direction present", present, false)
	checkMindmapField(t, "Direction", result.Direction, "")
	checkMindmapField(t, "warning", strings.Contains(result.Message, "WARNING"), false)
}

// A side Miro did not apply must be reported rather than passed off as
// success. Miro does this when x and y put the node on the other side.
func TestCreateMindmapNode_WarnsWhenDirectionNotApplied(t *testing.T) {
	for kept, want := range map[string]string{"end": "Miro reported 'end'", "": "Miro reported 'none'"} {
		var body map[string]interface{}
		result, err := createWithDirection(directionClient(t, kept, &body), "root1", "left")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		checkMindmapField(t, "Direction", result.Direction, kept)
		checkMindmapField(t, "warning names the side", strings.Contains(result.Message, want), true)
	}
}

// The node exists once the create succeeds. If reading its side back fails, the
// caller still needs the ID, and an error would invite a second create.
func TestCreateMindmapNode_KeepsNodeWhenReadBackFails(t *testing.T) {
	client := newMindmapTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "{}", http.StatusNotFound)
			return
		}
		writeJSON(w, directionNodeWire(""))
	})
	result, err := createWithDirection(client, "root1", "left")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkMindmapField(t, "ID", result.ID, "n1")
	checkMindmapField(t, "warning", strings.Contains(result.Message, "WARNING: the node was created, but its side could not be read back"), true)
}

// The extra read is only for a side the create response left open.
func TestCreateMindmapNode_ReadsBackOnlyWhenNeeded(t *testing.T) {
	cases := []struct {
		name, requested, answered string
		reads                     int
	}{
		{"no side requested", "", "", 0},
		{"create response has the side", "left", "start", 0},
		{"create response has no side", "left", "", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var reads atomic.Int32
			client := newMindmapTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					reads.Add(1)
					writeJSON(w, directionNodeWire("start"))
					return
				}
				writeJSON(w, directionNodeWire(tc.answered))
			})
			if _, err := createWithDirection(client, "root1", tc.requested); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			checkMindmapField(t, "reads", int(reads.Load()), tc.reads)
		})
	}
}

func TestCreateMindmapNode_RejectsInvalidDirection(t *testing.T) {
	client := newTestClientWithServer("http://localhost")
	cases := []struct{ parent, direction, want string }{
		{"root1", "up", "invalid direction"},
		{"root1", "both", "invalid direction"},
		{"", "left", "requires parent_id"},
	}
	for _, tc := range cases {
		_, err := createWithDirection(client, tc.parent, tc.direction)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("direction %q: err = %v, want %q", tc.direction, err, tc.want)
		}
	}
}

func TestGetMindmapNode_ReturnsDirection(t *testing.T) {
	var body map[string]interface{}
	client := directionClient(t, "start", &body)
	result, err := client.GetMindmapNode(context.Background(), GetMindmapNodeArgs{BoardID: "board123", NodeID: "n1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkMindmapField(t, "Direction", result.Direction, "start")
}

func TestListMindmapNodes_ReturnsDirection(t *testing.T) {
	client := newMindmapTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, mindmapListPayload("", directionNodeWire("end"), directionNodeWire("")))
	})
	result, err := client.ListMindmapNodes(context.Background(), ListMindmapNodesArgs{BoardID: "board123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkMindmapField(t, "count", len(result.Nodes), 2)
	checkMindmapField(t, "Direction[0]", result.Nodes[0].Direction, "end")
	checkMindmapField(t, "Direction[1]", result.Nodes[1].Direction, "")
}
