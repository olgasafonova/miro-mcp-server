package miro

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// captureConnectorBody starts a server that records the decoded request body
// and answers with a minimal connector.
func captureConnectorBody(t *testing.T) (*Client, *map[string]interface{}) {
	t.Helper()
	body := map[string]interface{}{}
	client := newConnectorTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		writeJSON(w, map[string]interface{}{"id": "conn1"})
	})
	return client, &body
}

// checkEndpoint compares one endpoint object of a captured request body.
func checkEndpoint(t *testing.T, body map[string]interface{}, key string, want map[string]interface{}) {
	t.Helper()
	got, _ := body[key].(map[string]interface{})
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", key, got, want)
	}
}

func TestCreateConnector_Anchors(t *testing.T) {
	tests := []struct {
		name      string
		anchors   ConnectorAnchorArgs
		wantStart map[string]interface{}
		wantEnd   map[string]interface{}
	}{
		{
			name:      "no anchors sends ids only",
			wantStart: map[string]interface{}{"id": "a"},
			wantEnd:   map[string]interface{}{"id": "b"},
		},
		{
			name:      "side on each end",
			anchors:   ConnectorAnchorArgs{StartSnapTo: "right", EndSnapTo: "LEFT"},
			wantStart: map[string]interface{}{"id": "a", "snapTo": "right"},
			wantEnd:   map[string]interface{}{"id": "b", "snapTo": "left"},
		},
		{
			name: "percentage position on start, side on end",
			anchors: ConnectorAnchorArgs{
				StartPosition: &ConnectorAnchor{X: "50%", Y: "0%"},
				EndSnapTo:     "bottom",
			},
			wantStart: map[string]interface{}{"id": "a", "position": map[string]interface{}{"x": "50%", "y": "0%"}},
			wantEnd:   map[string]interface{}{"id": "b", "snapTo": "bottom"},
		},
		{
			name:      "bare numbers read as percentages",
			anchors:   ConnectorAnchorArgs{EndPosition: &ConnectorAnchor{X: "12.5", Y: " 100 % "}},
			wantStart: map[string]interface{}{"id": "a"},
			wantEnd:   map[string]interface{}{"id": "b", "position": map[string]interface{}{"x": "12.5%", "y": "100%"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, body := captureConnectorBody(t)
			_, err := client.CreateConnector(context.Background(), CreateConnectorArgs{
				BoardID: "board1", StartItemID: "a", EndItemID: "b", ConnectorAnchorArgs: tt.anchors,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			checkEndpoint(t, *body, "startItem", tt.wantStart)
			checkEndpoint(t, *body, "endItem", tt.wantEnd)
		})
	}
}

func TestConnectorAnchors_InvalidRejected(t *testing.T) {
	tests := []struct {
		name    string
		anchors ConnectorAnchorArgs
		wantErr string
	}{
		{"side and position on one end", ConnectorAnchorArgs{StartSnapTo: "top", StartPosition: &ConnectorAnchor{X: "0%", Y: "0%"}}, "start_snap_to and start_position are mutually exclusive"},
		{"unknown side", ConnectorAnchorArgs{EndSnapTo: "middle"}, `end_snap_to "middle" is invalid`},
		{"above 100 percent", ConnectorAnchorArgs{StartPosition: &ConnectorAnchor{X: "101%", Y: "50%"}}, "start_position.x \"101%\" is out of range"},
		{"negative percent", ConnectorAnchorArgs{EndPosition: &ConnectorAnchor{X: "50%", Y: "-5%"}}, "end_position.y \"-5%\" is out of range"},
		{"not a number", ConnectorAnchorArgs{EndPosition: &ConnectorAnchor{X: "half", Y: "50%"}}, "end_position.x \"half\" is not a percentage"},
		{"missing axis", ConnectorAnchorArgs{StartPosition: &ConnectorAnchor{X: "50%"}}, "start_position.y is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newConnectorTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				t.Error("request sent despite invalid anchors")
			})
			_, createErr := client.CreateConnector(context.Background(), CreateConnectorArgs{
				BoardID: "board1", StartItemID: "a", EndItemID: "b", ConnectorAnchorArgs: tt.anchors,
			})
			_, updateErr := client.UpdateConnector(context.Background(), UpdateConnectorArgs{
				BoardID: "board1", ConnectorID: "conn1", ConnectorAnchorArgs: tt.anchors,
			})
			for _, err := range []error{createErr, updateErr} {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %v, want it to contain %q", err, tt.wantErr)
				}
			}
		})
	}
}

func TestUpdateConnector_AnchorsOnly(t *testing.T) {
	client, body := captureConnectorBody(t)
	_, err := client.UpdateConnector(context.Background(), UpdateConnectorArgs{
		BoardID: "board1", ConnectorID: "conn1",
		ConnectorAnchorArgs: ConnectorAnchorArgs{EndPosition: &ConnectorAnchor{X: "100%", Y: "50%"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkEndpoint(t, *body, "endItem", map[string]interface{}{"position": map[string]interface{}{"x": "100%", "y": "50%"}})
	if _, sent := (*body)["startItem"]; sent {
		t.Error("startItem sent although the caller left the start end alone")
	}
}

func TestConnectorReads_ReturnAnchors(t *testing.T) {
	connector := map[string]interface{}{
		"id":        "conn1",
		"startItem": map[string]interface{}{"id": "a", "position": map[string]interface{}{"x": "100%", "y": "50%"}},
		"endItem":   map[string]interface{}{"id": "b"},
	}
	client := newConnectorTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/connectors") {
			writeJSON(w, map[string]interface{}{"data": []interface{}{connector}})
			return
		}
		writeJSON(w, connector)
	})
	want := ConnectorAnchors{StartPosition: &ConnectorAnchor{X: "100%", Y: "50%"}}

	got, err := client.GetConnector(context.Background(), GetConnectorArgs{BoardID: "board1", ConnectorID: "conn1"})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !reflect.DeepEqual(got.ConnectorAnchors, want) {
		t.Errorf("get anchors = %+v, want %+v", got.ConnectorAnchors, want)
	}

	list, err := client.ListConnectors(context.Background(), ListConnectorsArgs{BoardID: "board1"})
	if err != nil || len(list.Connectors) != 1 {
		t.Fatalf("list: %v, %d connectors", err, len(list.Connectors))
	}
	if !reflect.DeepEqual(list.Connectors[0].ConnectorAnchors, want) {
		t.Errorf("list anchors = %+v, want %+v", list.Connectors[0].ConnectorAnchors, want)
	}
}
