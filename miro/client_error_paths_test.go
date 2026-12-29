package miro

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

// Error-path contract for the whole client. Every API method has to surface a
// Miro error as an *APIError, report an unreadable response as a parse failure,
// and reject an empty board ID before sending anything. The code widget file
// (client_codewidgets_errors_test.go) set the pattern for six operations; this
// table applies it to all of them, and TestClientOps_CoverEveryMethod fails
// when a new method is added without a row.

// clientOp binds an operation name to a client call whose arguments are valid
// apart from the board ID, which each scenario supplies.
type clientOp struct {
	name string
	call func(ctx context.Context, c *Client, boardID string) error
	// ignoresBody marks calls that never decode the response, so an unreadable
	// body is still a success.
	ignoresBody bool
	// noBoard marks calls that take no board ID.
	noBoard bool
}

// opsTestedElsewhere lists the methods whose failures don't follow the shared
// contract, with the reason they are not in the table.
var opsTestedElsewhere = map[string]string{
	"BulkCreate":             "reports per-item failures in the result",
	"BulkUpdate":             "reports per-item failures in the result",
	"BulkDelete":             "reports per-item failures in the result",
	"CreateStickyGrid":       "creates several items from one call",
	"CreateFromSVG":          "creates several items from one call",
	"UpdateFromSVG":          "creates, updates and deletes several items from one call",
	"GenerateDiagram":        "creates several items from one call",
	"UploadImage":            "needs a file on disk",
	"UploadDocument":         "needs a file on disk",
	"UpdateImageFromFile":    "needs a file on disk",
	"UpdateDocumentFromFile": "needs a file on disk",
}

// op adapts a typed client method to the uniform shape clientOp needs.
func op[Args, Result any](method func(*Client, context.Context, Args) (Result, error), args func(boardID string) Args) func(context.Context, *Client, string) error {
	return func(ctx context.Context, c *Client, boardID string) error {
		_, err := method(c, ctx, args(boardID))
		return err
	}
}

func boardAndMemberOps() []clientOp {
	return []clientOp{
		{name: "ListBoards", noBoard: true, call: op((*Client).ListBoards, func(string) ListBoardsArgs { return ListBoardsArgs{} })},
		{name: "GetBoard", call: op((*Client).GetBoard, func(b string) GetBoardArgs { return GetBoardArgs{BoardID: b} })},
		{name: "CreateBoard", noBoard: true, call: op((*Client).CreateBoard, func(string) CreateBoardArgs { return CreateBoardArgs{Name: "Plan"} })},
		{name: "CopyBoard", call: op((*Client).CopyBoard, func(b string) CopyBoardArgs { return CopyBoardArgs{BoardID: b} })},
		{name: "UpdateBoard", call: op((*Client).UpdateBoard, func(b string) UpdateBoardArgs { return UpdateBoardArgs{BoardID: b, Name: "Plan"} })},
		{name: "DeleteBoard", ignoresBody: true, call: op((*Client).DeleteBoard, func(b string) DeleteBoardArgs { return DeleteBoardArgs{BoardID: b} })},
		{name: "FindBoardByName", noBoard: true, call: op((*Client).FindBoardByName, func(string) string { return "Plan" })},
		{name: "FindBoardByNameTool", noBoard: true, call: op((*Client).FindBoardByNameTool, func(string) FindBoardByNameArgs { return FindBoardByNameArgs{Name: "Plan"} })},
		{name: "GetBoardSummary", call: op((*Client).GetBoardSummary, func(b string) GetBoardSummaryArgs { return GetBoardSummaryArgs{BoardID: b} })},
		{name: "GetBoardContent", call: op((*Client).GetBoardContent, func(b string) GetBoardContentArgs { return GetBoardContentArgs{BoardID: b} })},
		{name: "GetBoardPicture", call: op((*Client).GetBoardPicture, func(b string) GetBoardPictureArgs { return GetBoardPictureArgs{BoardID: b} })},
		{name: "ListBoardMembers", call: op((*Client).ListBoardMembers, func(b string) ListBoardMembersArgs { return ListBoardMembersArgs{BoardID: b} })},
		{name: "GetBoardMember", call: op((*Client).GetBoardMember, func(b string) GetBoardMemberArgs { return GetBoardMemberArgs{BoardID: b, MemberID: "m1"} })},
		{name: "ShareBoard", ignoresBody: true, call: op((*Client).ShareBoard, func(b string) ShareBoardArgs { return ShareBoardArgs{BoardID: b, Email: "jane@example.com"} })},
		{name: "UpdateBoardMember", call: op((*Client).UpdateBoardMember, func(b string) UpdateBoardMemberArgs {
			return UpdateBoardMemberArgs{BoardID: b, MemberID: "m1", Role: "editor"}
		})},
		{name: "RemoveBoardMember", ignoresBody: true, call: op((*Client).RemoveBoardMember, func(b string) RemoveBoardMemberArgs { return RemoveBoardMemberArgs{BoardID: b, MemberID: "m1"} })},
	}
}

func itemReadOps() []clientOp {
	return []clientOp{
		{name: "ListItems", call: op((*Client).ListItems, func(b string) ListItemsArgs { return ListItemsArgs{BoardID: b} })},
		{name: "ListAllItems", call: op((*Client).ListAllItems, func(b string) ListAllItemsArgs { return ListAllItemsArgs{BoardID: b} })},
		{name: "SearchBoard", call: op((*Client).SearchBoard, func(b string) SearchBoardArgs { return SearchBoardArgs{BoardID: b, Query: "x"} })},
		{name: "GetItem", call: op((*Client).GetItem, func(b string) GetItemArgs { return GetItemArgs{BoardID: b, ItemID: "1"} })},
		{name: "GetImage", call: op((*Client).GetImage, func(b string) GetImageArgs { return GetImageArgs{BoardID: b, ItemID: "1"} })},
		{name: "GetDocument", call: op((*Client).GetDocument, func(b string) GetDocumentArgs { return GetDocumentArgs{BoardID: b, ItemID: "1"} })},
		{name: "GetAppCard", call: op((*Client).GetAppCard, func(b string) GetAppCardArgs { return GetAppCardArgs{BoardID: b, ItemID: "1"} })},
		{name: "GetDocFormat", call: op((*Client).GetDocFormat, func(b string) GetDocFormatArgs { return GetDocFormatArgs{BoardID: b, ItemID: "1"} })},
		{name: "GetFrame", call: op((*Client).GetFrame, func(b string) GetFrameArgs { return GetFrameArgs{BoardID: b, FrameID: "1"} })},
		{name: "GetFrameItems", call: op((*Client).GetFrameItems, func(b string) GetFrameItemsArgs { return GetFrameItemsArgs{BoardID: b, FrameID: "1"} })},
		{name: "ListTables", call: op((*Client).ListTables, func(b string) ListTablesArgs { return ListTablesArgs{BoardID: b} })},
		{name: "GetTable", call: op((*Client).GetTable, func(b string) GetTableArgs { return GetTableArgs{BoardID: b, ItemID: "1"} })},
		{name: "ListDiagrams", call: op((*Client).ListDiagrams, func(b string) ListDiagramsArgs { return ListDiagramsArgs{BoardID: b} })},
		{name: "GetDiagram", call: op((*Client).GetDiagram, func(b string) GetDiagramArgs { return GetDiagramArgs{BoardID: b, ItemID: "1"} })},
		{name: "ReadBoardSVG", call: op((*Client).ReadBoardSVG, func(b string) ReadBoardSVGArgs { return ReadBoardSVGArgs{BoardID: b} })},
	}
}

func itemCreateOps() []clientOp {
	return []clientOp{
		{name: "CreateSticky", call: op((*Client).CreateSticky, func(b string) CreateStickyArgs { return CreateStickyArgs{BoardID: b, Content: "x"} })},
		{name: "CreateShape", call: op((*Client).CreateShape, func(b string) CreateShapeArgs { return CreateShapeArgs{BoardID: b, Shape: "circle"} })},
		{name: "CreateShapeExperimental", call: op((*Client).CreateShapeExperimental, func(b string) CreateShapeExperimentalArgs {
			return CreateShapeExperimentalArgs{BoardID: b, Shape: "flow_chart_process"}
		})},
		{name: "CreateFlowchartShape", call: op((*Client).CreateFlowchartShape, func(b string) CreateFlowchartShapeArgs {
			return CreateFlowchartShapeArgs{BoardID: b, Shape: "flow_chart_process"}
		})},
		{name: "CreateText", call: op((*Client).CreateText, func(b string) CreateTextArgs { return CreateTextArgs{BoardID: b, Content: "x"} })},
		{name: "CreateFrame", call: op((*Client).CreateFrame, func(b string) CreateFrameArgs { return CreateFrameArgs{BoardID: b, Title: "x"} })},
		{name: "CreateCard", call: op((*Client).CreateCard, func(b string) CreateCardArgs { return CreateCardArgs{BoardID: b, Title: "x"} })},
		{name: "CreateAppCard", call: op((*Client).CreateAppCard, func(b string) CreateAppCardArgs { return CreateAppCardArgs{BoardID: b, Title: "x"} })},
		{name: "CreateImage", call: op((*Client).CreateImage, func(b string) CreateImageArgs { return CreateImageArgs{BoardID: b, URL: "https://example.com/a.png"} })},
		{name: "CreateDocument", call: op((*Client).CreateDocument, func(b string) CreateDocumentArgs {
			return CreateDocumentArgs{BoardID: b, URL: "https://example.com/a.pdf"}
		})},
		{name: "CreateDocFormat", call: op((*Client).CreateDocFormat, func(b string) CreateDocFormatArgs { return CreateDocFormatArgs{BoardID: b, Content: "# x"} })},
		{name: "CreateEmbed", call: op((*Client).CreateEmbed, func(b string) CreateEmbedArgs { return CreateEmbedArgs{BoardID: b, URL: "https://example.com/v"} })},
	}
}

func itemChangeOps() []clientOp {
	text := "new text"
	return []clientOp{
		{name: "UpdateItem", ignoresBody: true, call: op((*Client).UpdateItem, func(b string) UpdateItemArgs { return UpdateItemArgs{BoardID: b, ItemID: "1", Content: &text} })},
		{name: "UpdateSticky", call: op((*Client).UpdateSticky, func(b string) UpdateStickyArgs { return UpdateStickyArgs{BoardID: b, ItemID: "1", Content: &text} })},
		{name: "UpdateShape", call: op((*Client).UpdateShape, func(b string) UpdateShapeArgs { return UpdateShapeArgs{BoardID: b, ItemID: "1", Content: &text} })},
		{name: "UpdateText", call: op((*Client).UpdateText, func(b string) UpdateTextArgs { return UpdateTextArgs{BoardID: b, ItemID: "1", Content: &text} })},
		{name: "UpdateCard", call: op((*Client).UpdateCard, func(b string) UpdateCardArgs { return UpdateCardArgs{BoardID: b, ItemID: "1", Title: &text} })},
		{name: "UpdateAppCard", call: op((*Client).UpdateAppCard, func(b string) UpdateAppCardArgs { return UpdateAppCardArgs{BoardID: b, ItemID: "1", Title: text} })},
		{name: "UpdateImage", call: op((*Client).UpdateImage, func(b string) UpdateImageArgs { return UpdateImageArgs{BoardID: b, ItemID: "1", Title: &text} })},
		{name: "UpdateDocument", call: op((*Client).UpdateDocument, func(b string) UpdateDocumentArgs { return UpdateDocumentArgs{BoardID: b, ItemID: "1", Title: &text} })},
		{name: "UpdateEmbed", call: op((*Client).UpdateEmbed, func(b string) UpdateEmbedArgs { return UpdateEmbedArgs{BoardID: b, ItemID: "1", Mode: &text} })},
		{name: "UpdateDocFormat", call: op((*Client).UpdateDocFormat, func(b string) UpdateDocFormatArgs {
			return UpdateDocFormatArgs{BoardID: b, ItemID: "1", Content: "# x"}
		})},
		{name: "UpdateFrame", ignoresBody: true, call: op((*Client).UpdateFrame, func(b string) UpdateFrameArgs { return UpdateFrameArgs{BoardID: b, FrameID: "1", Title: &text} })},
		{name: "DeleteItem", ignoresBody: true, call: op((*Client).DeleteItem, func(b string) DeleteItemArgs { return DeleteItemArgs{BoardID: b, ItemID: "1"} })},
		{name: "DeleteAppCard", ignoresBody: true, call: op((*Client).DeleteAppCard, func(b string) DeleteAppCardArgs { return DeleteAppCardArgs{BoardID: b, ItemID: "1"} })},
		{name: "DeleteDocFormat", ignoresBody: true, call: op((*Client).DeleteDocFormat, func(b string) DeleteDocFormatArgs { return DeleteDocFormatArgs{BoardID: b, ItemID: "1"} })},
		{name: "DeleteFrame", ignoresBody: true, call: op((*Client).DeleteFrame, func(b string) DeleteFrameArgs { return DeleteFrameArgs{BoardID: b, FrameID: "1"} })},
	}
}

func tagConnectorAndGroupOps() []clientOp {
	pair := []string{"1", "2"}
	return []clientOp{
		{name: "CreateTag", call: op((*Client).CreateTag, func(b string) CreateTagArgs { return CreateTagArgs{BoardID: b, Title: "x"} })},
		{name: "ListTags", call: op((*Client).ListTags, func(b string) ListTagsArgs { return ListTagsArgs{BoardID: b} })},
		{name: "GetTag", call: op((*Client).GetTag, func(b string) GetTagArgs { return GetTagArgs{BoardID: b, TagID: "1"} })},
		{name: "UpdateTag", call: op((*Client).UpdateTag, func(b string) UpdateTagArgs { return UpdateTagArgs{BoardID: b, TagID: "1", Title: "x", Color: "red"} })},
		{name: "DeleteTag", ignoresBody: true, call: op((*Client).DeleteTag, func(b string) DeleteTagArgs { return DeleteTagArgs{BoardID: b, TagID: "1"} })},
		{name: "AttachTag", ignoresBody: true, call: op((*Client).AttachTag, func(b string) AttachTagArgs { return AttachTagArgs{BoardID: b, ItemID: "1", TagID: "2"} })},
		{name: "DetachTag", ignoresBody: true, call: op((*Client).DetachTag, func(b string) DetachTagArgs { return DetachTagArgs{BoardID: b, ItemID: "1", TagID: "2"} })},
		{name: "GetItemTags", call: op((*Client).GetItemTags, func(b string) GetItemTagsArgs { return GetItemTagsArgs{BoardID: b, ItemID: "1"} })},
		{name: "GetItemsByTag", call: op((*Client).GetItemsByTag, func(b string) GetItemsByTagArgs { return GetItemsByTagArgs{BoardID: b, TagID: "1"} })},
		{name: "ListConnectors", call: op((*Client).ListConnectors, func(b string) ListConnectorsArgs { return ListConnectorsArgs{BoardID: b} })},
		{name: "GetConnector", call: op((*Client).GetConnector, func(b string) GetConnectorArgs { return GetConnectorArgs{BoardID: b, ConnectorID: "1"} })},
		{name: "CreateConnector", call: op((*Client).CreateConnector, func(b string) CreateConnectorArgs {
			return CreateConnectorArgs{BoardID: b, StartItemID: "1", EndItemID: "2"}
		})},
		{name: "UpdateConnector", ignoresBody: true, call: op((*Client).UpdateConnector, func(b string) UpdateConnectorArgs {
			return UpdateConnectorArgs{BoardID: b, ConnectorID: "1", Caption: "x"}
		})},
		{name: "DeleteConnector", ignoresBody: true, call: op((*Client).DeleteConnector, func(b string) DeleteConnectorArgs { return DeleteConnectorArgs{BoardID: b, ConnectorID: "1"} })},
		{name: "CreateGroup", call: op((*Client).CreateGroup, func(b string) CreateGroupArgs { return CreateGroupArgs{BoardID: b, ItemIDs: pair} })},
		{name: "ListGroups", call: op((*Client).ListGroups, func(b string) ListGroupsArgs { return ListGroupsArgs{BoardID: b} })},
		{name: "GetGroup", call: op((*Client).GetGroup, func(b string) GetGroupArgs { return GetGroupArgs{BoardID: b, GroupID: "1"} })},
		{name: "GetGroupItems", call: op((*Client).GetGroupItems, func(b string) GetGroupItemsArgs { return GetGroupItemsArgs{BoardID: b, GroupID: "1"} })},
		{name: "UpdateGroup", call: op((*Client).UpdateGroup, func(b string) UpdateGroupArgs { return UpdateGroupArgs{BoardID: b, GroupID: "1", ItemIDs: pair} })},
		{name: "DeleteGroup", ignoresBody: true, call: op((*Client).DeleteGroup, func(b string) DeleteGroupArgs { return DeleteGroupArgs{BoardID: b, GroupID: "1"} })},
	}
}

func experimentalOps() []clientOp {
	return []clientOp{
		{name: "CreateMindmapNode", call: op((*Client).CreateMindmapNode, func(b string) CreateMindmapNodeArgs { return CreateMindmapNodeArgs{BoardID: b, Content: "x"} })},
		{name: "GetMindmapNode", call: op((*Client).GetMindmapNode, func(b string) GetMindmapNodeArgs { return GetMindmapNodeArgs{BoardID: b, NodeID: "1"} })},
		{name: "ListMindmapNodes", call: op((*Client).ListMindmapNodes, func(b string) ListMindmapNodesArgs { return ListMindmapNodesArgs{BoardID: b} })},
		{name: "DeleteMindmapNode", ignoresBody: true, call: op((*Client).DeleteMindmapNode, func(b string) DeleteMindmapNodeArgs { return DeleteMindmapNodeArgs{BoardID: b, NodeID: "1"} })},
		{name: "CreateCodeWidget", call: op((*Client).CreateCodeWidget, func(b string) CreateCodeWidgetArgs { return CreateCodeWidgetArgs{BoardID: b, Code: "x"} })},
		{name: "GetCodeWidget", call: op((*Client).GetCodeWidget, func(b string) GetCodeWidgetArgs { return GetCodeWidgetArgs{BoardID: b, ItemID: "1"} })},
		{name: "ListCodeWidgets", call: op((*Client).ListCodeWidgets, func(b string) ListCodeWidgetsArgs { return ListCodeWidgetsArgs{BoardID: b} })},
		{name: "UpdateCodeWidget", ignoresBody: true, call: op((*Client).UpdateCodeWidget, func(b string) UpdateCodeWidgetArgs { return UpdateCodeWidgetArgs{BoardID: b, ItemID: "1", Code: "y"} })},
		{name: "MoveCodeWidget", ignoresBody: true, call: op((*Client).MoveCodeWidget, func(b string) MoveCodeWidgetArgs { return MoveCodeWidgetArgs{BoardID: b, ItemID: "1", X: 1} })},
		{name: "DeleteCodeWidget", ignoresBody: true, call: op((*Client).DeleteCodeWidget, func(b string) DeleteCodeWidgetArgs { return DeleteCodeWidgetArgs{BoardID: b, ItemID: "1"} })},
		{name: "CreateComment", call: op((*Client).CreateComment, func(b string) CreateCommentArgs { return CreateCommentArgs{BoardID: b, Content: "x"} })},
		{name: "ListComments", call: op((*Client).ListComments, func(b string) ListCommentsArgs { return ListCommentsArgs{BoardID: b} })},
		{name: "GetComment", call: op((*Client).GetComment, func(b string) GetCommentArgs { return GetCommentArgs{BoardID: b, CommentID: "1"} })},
		{name: "ReplyComment", call: op((*Client).ReplyComment, func(b string) ReplyCommentArgs { return ReplyCommentArgs{BoardID: b, CommentID: "1", Content: "x"} })},
		{name: "ResolveComment", call: op((*Client).ResolveComment, func(b string) ResolveCommentArgs { return ResolveCommentArgs{BoardID: b, CommentID: "1"} })},
	}
}

func accountOps() []clientOp {
	return []clientOp{
		{name: "ValidateToken", noBoard: true, call: func(ctx context.Context, c *Client, _ string) error {
			_, err := c.ValidateToken(ctx)
			return err
		}},
		{name: "WhoAmI", noBoard: true, call: op((*Client).WhoAmI, func(string) WhoAmIArgs { return WhoAmIArgs{} })},
		{name: "CreateExportJob", call: op((*Client).CreateExportJob, func(b string) CreateExportJobArgs { return CreateExportJobArgs{OrgID: "org1", BoardIDs: []string{b}} })},
		{name: "GetExportJobStatus", noBoard: true, call: op((*Client).GetExportJobStatus, func(string) GetExportJobStatusArgs { return GetExportJobStatusArgs{OrgID: "org1", JobID: "1"} })},
		{name: "GetExportJobResults", noBoard: true, call: op((*Client).GetExportJobResults, func(string) GetExportJobResultsArgs { return GetExportJobResultsArgs{OrgID: "org1", JobID: "1"} })},
		{name: "GetOrgAuditLogs", noBoard: true, call: op((*Client).GetOrgAuditLogs, func(string) GetOrgAuditLogsArgs {
			return GetOrgAuditLogsArgs{CreatedAfter: "2026-08-01T00:00:00Z", CreatedBefore: "2026-08-14T00:00:00Z"}
		})},
	}
}

func allClientOps() []clientOp {
	var ops []clientOp
	for _, group := range [][]clientOp{
		boardAndMemberOps(), itemReadOps(), itemCreateOps(), itemChangeOps(),
		tagConnectorAndGroupOps(), experimentalOps(), accountOps(),
	} {
		ops = append(ops, group...)
	}
	return ops
}

// fixedServer answers every request with one status and body, and counts them.
func fixedServer(t *testing.T, status int, body string) (*Client, *atomic.Int64) {
	t.Helper()
	var hits atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return newTestClientWithServer(server.URL), &hits
}

// clientOpNames returns the names in the table, and fails on a duplicate.
func clientOpNames(t *testing.T) map[string]bool {
	t.Helper()
	names := make(map[string]bool)
	for _, o := range allClientOps() {
		if names[o.name] {
			t.Errorf("%s is listed twice", o.name)
		}
		names[o.name] = true
	}
	return names
}

func TestClientOps_CoverEveryMethod(t *testing.T) {
	inTable := clientOpNames(t)

	iface := reflect.TypeFor[MiroClient]()
	for i := range iface.NumMethod() {
		name := iface.Method(i).Name
		_, elsewhere := opsTestedElsewhere[name]
		if inTable[name] == elsewhere {
			t.Errorf("%s must be either in the table or in opsTestedElsewhere (table: %v, elsewhere: %v)", name, inTable[name], elsewhere)
		}
	}
}

func TestClientOps_SurfaceMiroErrors(t *testing.T) {
	for _, o := range allClientOps() {
		t.Run(o.name, func(t *testing.T) {
			client, hits := fixedServer(t, http.StatusBadRequest, `{"status":400,"code":"invalidParameters","message":"rejected by the test"}`)

			err := o.call(context.Background(), client, "board123")

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("got %v, want an *APIError", err)
			}
			if apiErr.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", apiErr.StatusCode)
			}
			if !strings.Contains(err.Error(), "rejected by the test") {
				t.Errorf("error %q lost Miro's message", err)
			}
			if hits.Load() == 0 {
				t.Error("no request was sent")
			}
		})
	}
}

func TestClientOps_ReportUnreadableResponses(t *testing.T) {
	for _, o := range allClientOps() {
		t.Run(o.name, func(t *testing.T) {
			client, _ := fixedServer(t, http.StatusOK, `<html>not json</html>`)

			err := o.call(context.Background(), client, "board123")

			if o.ignoresBody {
				if err != nil {
					t.Errorf("got %v, want success: this call doesn't read the response", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "parse") {
				t.Errorf("got %v, want a parse error", err)
			}
		})
	}
}

func TestClientOps_RejectEmptyBoardIDBeforeSending(t *testing.T) {
	for _, o := range allClientOps() {
		if o.noBoard {
			continue
		}
		t.Run(o.name, func(t *testing.T) {
			client, hits := fixedServer(t, http.StatusOK, `{}`)

			if err := o.call(context.Background(), client, ""); err == nil {
				t.Error("an empty board ID was accepted")
			}
			if n := hits.Load(); n != 0 {
				t.Errorf("%d request(s) sent, want none", n)
			}
		})
	}
}
