package miro

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// itemTypesOffered is the type list every tool on GET /v2/boards/{id}/items
// offers. ListItemsArgs says where it comes from and what is left out.
const itemTypesOffered = "sticky_note, shape, text, frame, card, app_card, image, document, embed, doc_format, data_table_format"

// itemTypesSearched is the shorter list miro_search_board offers.
// SearchBoardArgs says why it is shorter.
const itemTypesSearched = "sticky_note, shape, text, frame, card, app_card, image, document, embed, doc_format"

// typeFilterDescription returns the description the caller sees on the "type"
// argument of a tool.
func typeFilterDescription(t *testing.T, args any) string {
	t.Helper()
	field, ok := reflect.TypeOf(args).FieldByName("Type")
	if !ok {
		t.Fatalf("%T has no Type field", args)
	}
	return field.Tag.Get("jsonschema")
}

// Regression (bead miro-mcp-server-wbb): four tools filter on the same
// endpoint and each listed a different set of types. Struct tags cannot share
// a constant, so this test is what keeps the four lists the same.
func TestItemTypeFilter_ListsDoNotDriftApart(t *testing.T) {
	tests := []struct {
		name string
		args any
		want string
	}{
		{"miro_list_items", ListItemsArgs{}, itemTypesOffered},
		{"miro_list_all_items", ListAllItemsArgs{}, itemTypesOffered},
		{"miro_get_frame_items", GetFrameItemsArgs{}, itemTypesOffered},
		{"miro_search_board", SearchBoardArgs{}, itemTypesSearched},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := "Filter by item type: " + tt.want
			if got := typeFilterDescription(t, tt.args); got != want {
				t.Errorf("type description\n got: %s\nwant: %s", got, want)
			}
		})
	}
}

// itemTypeFilterCalls runs each of the four tools with the given type filter.
func itemTypeFilterCalls(c *Client, itemType string) map[string]func() error {
	ctx := context.Background()
	const board = "board123"
	return map[string]func() error{
		"ListItems": func() error {
			_, err := c.ListItems(ctx, ListItemsArgs{BoardID: board, Type: itemType})
			return err
		},
		"ListAllItems": func() error {
			_, err := c.ListAllItems(ctx, ListAllItemsArgs{BoardID: board, Type: itemType})
			return err
		},
		"GetFrameItems": func() error {
			_, err := c.GetFrameItems(ctx, GetFrameItemsArgs{BoardID: board, FrameID: "frame123", Type: itemType})
			return err
		},
		"SearchBoard": func() error {
			_, err := c.SearchBoard(ctx, SearchBoardArgs{BoardID: board, Query: "budget", Type: itemType})
			return err
		},
	}
}

// Miro answers type=connector with a bare "Bad Request" (checked live
// 29-12-2026), which does not say where connectors are. The call must stop
// here and name the tool that lists them.
func TestItemTypeFilter_ConnectorNamesTheRightTool(t *testing.T) {
	client := newItemTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("request sent to Miro: %s", r.URL)
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]interface{}{"status": 400, "message": "Bad Request"})
	})

	for _, itemType := range []string{"connector", "Connector"} {
		for name, call := range itemTypeFilterCalls(client, itemType) {
			t.Run(name+"/"+itemType, func(t *testing.T) {
				err := call()
				if err == nil {
					t.Fatal("expected an error")
				}
				if !strings.Contains(err.Error(), "miro_list_connectors") {
					t.Errorf("error = %q, want it to name miro_list_connectors", err)
				}
			})
		}
	}
}

// Only connector is stopped here. Any other type goes to Miro unchanged, so a
// type Miro adds later works without a new release.
func TestItemTypeFilter_OtherTypesReachMiro(t *testing.T) {
	for _, itemType := range append(strings.Split(itemTypesOffered, ", "), "a_type_miro_adds_later") {
		var sent string
		client := newItemTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			sent = r.URL.Query().Get("type")
			writeJSON(w, map[string]interface{}{"data": []interface{}{}, "size": 0})
		})

		for name, call := range itemTypeFilterCalls(client, itemType) {
			t.Run(name+"/"+itemType, func(t *testing.T) {
				sent = ""
				if err := call(); err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				checkItemField(t, "type sent", sent, itemType)
			})
		}
	}
}
