package miro

import (
	"context"
	"strings"
	"testing"
)

// Arguments Miro would refuse, or misread, are caught before anything is sent,
// and the error names the argument.
func TestRejectedArguments(t *testing.T) {
	const badColor = "no-such-color"
	bad := strPtr(badColor)
	sideways := "sideways"
	tests := []struct {
		name string
		call func(context.Context, *Client, string) error
		want string
	}{
		{"app card field fill", op((*Client).CreateAppCard, func(b string) CreateAppCardArgs {
			return CreateAppCardArgs{BoardID: b, Title: "x", Fields: []AppCardField{{FillColor: badColor}}}
		}), "fields[0].fill_color"},
		{"app card field text", op((*Client).CreateAppCard, func(b string) CreateAppCardArgs {
			return CreateAppCardArgs{BoardID: b, Title: "x", Fields: []AppCardField{{Value: "ok"}, {TextColor: badColor}}}
		}), "fields[1].text_color"},
		{"app card update field", op((*Client).UpdateAppCard, func(b string) UpdateAppCardArgs {
			return UpdateAppCardArgs{BoardID: b, ItemID: "1", Fields: []AppCardField{{FillColor: badColor}}}
		}), "fields[0].fill_color"},
		{"connector color", op((*Client).UpdateConnector, func(b string) UpdateConnectorArgs {
			return UpdateConnectorArgs{BoardID: b, ConnectorID: "1", Color: badColor}
		}), "color"},
		{"frame color", op((*Client).UpdateFrame, func(b string) UpdateFrameArgs { return UpdateFrameArgs{BoardID: b, FrameID: "1", Color: bad} }), "color"},
		{"item color", op((*Client).UpdateItem, func(b string) UpdateItemArgs { return UpdateItemArgs{BoardID: b, ItemID: "1", Color: bad} }), "color"},
		{"shape alignment", op((*Client).CreateShape, func(b string) CreateShapeArgs {
			return CreateShapeArgs{BoardID: b, Shape: "circle", TextAlign: sideways}
		}), "text_align"},
		{"shape update fill", op((*Client).UpdateShape, func(b string) UpdateShapeArgs { return UpdateShapeArgs{BoardID: b, ItemID: "1", Color: bad} }), "color"},
		{"shape update text color", op((*Client).UpdateShape, func(b string) UpdateShapeArgs { return UpdateShapeArgs{BoardID: b, ItemID: "1", TextColor: bad} }), "text_color"},
		{"shape update alignment", op((*Client).UpdateShape, func(b string) UpdateShapeArgs { return UpdateShapeArgs{BoardID: b, ItemID: "1", TextAlign: &sideways} }), "text_align"},
		{"text color", op((*Client).CreateText, func(b string) CreateTextArgs { return CreateTextArgs{BoardID: b, Content: "x", Color: badColor} }), "color"},
		{"text update color", op((*Client).UpdateText, func(b string) UpdateTextArgs { return UpdateTextArgs{BoardID: b, ItemID: "1", Color: bad} }), "color"},

		{"item ID", op((*Client).UpdateItem, func(b string) UpdateItemArgs { return UpdateItemArgs{BoardID: b, ItemID: "../1"} }), "item_id"},
		{"shape ID", op((*Client).UpdateShape, func(b string) UpdateShapeArgs { return UpdateShapeArgs{BoardID: b, ItemID: "../1"} }), "item_id"},
		{"text ID", op((*Client).UpdateText, func(b string) UpdateTextArgs { return UpdateTextArgs{BoardID: b, ItemID: "../1"} }), "item_id"},
		{"card ID", op((*Client).UpdateCard, func(b string) UpdateCardArgs { return UpdateCardArgs{BoardID: b, ItemID: "../1"} }), "item_id"},
		{"commented item ID", op((*Client).CreateComment, func(b string) CreateCommentArgs { return CreateCommentArgs{BoardID: b, Content: "x", ItemID: "../1"} }), "item_id"},
		{"no comment ID", op((*Client).GetComment, func(b string) GetCommentArgs { return GetCommentArgs{BoardID: b} }), "comment_id is required"},
		{"empty reply", op((*Client).ReplyComment, func(b string) ReplyCommentArgs { return ReplyCommentArgs{BoardID: b, CommentID: "1"} }), "content is required"},

		{"export org", op((*Client).GetExportJobResults, func(string) GetExportJobResultsArgs { return GetExportJobResultsArgs{JobID: "j1"} }), "org_id"},
		{"export job", op((*Client).GetExportJobResults, func(string) GetExportJobResultsArgs { return GetExportJobResultsArgs{OrgID: "123"} }), "job_id is required"},
		{"audit sorting", op((*Client).GetOrgAuditLogs, func(string) GetOrgAuditLogsArgs {
			return GetOrgAuditLogsArgs{CreatedAfter: "2026-08-01T00:00:00Z", CreatedBefore: "2026-08-02T00:00:00Z", Sorting: sideways}
		}), "sorting must be ASC or DESC"},

		{"grid too large", op((*Client).CreateStickyGrid, func(b string) CreateStickyGridArgs {
			return CreateStickyGridArgs{BoardID: b, Contents: strings.Split(strings.Repeat("x,", 50)+"x", ",")}
		}), "maximum 50 stickies"},
		{"SVG too large", op((*Client).CreateFromSVG, func(b string) CreateFromSVGArgs {
			return CreateFromSVGArgs{BoardID: b, SVG: strings.Repeat("x", maxSVGDocumentBytes+1)}
		}), "svg exceeds"},
		{"SVG that isn't XML", op((*Client).CreateFromSVG, func(b string) CreateFromSVGArgs { return CreateFromSVGArgs{BoardID: b, SVG: "<svg"} }), "failed to parse SVG"},
		{"SVG without a board", op((*Client).UpdateFromSVG, func(string) UpdateFromSVGArgs { return UpdateFromSVGArgs{SVG: "<svg/>"} }), "board_id"},
		{"diagram without nodes", op((*Client).GenerateDiagram, func(b string) GenerateDiagramArgs { return GenerateDiagramArgs{BoardID: b, Diagram: "flowchart TD"} }), "failed to parse diagram"},
		{"diagram with the wrong arrow", op((*Client).GenerateDiagram, func(b string) GenerateDiagramArgs {
			return GenerateDiagramArgs{BoardID: b, Diagram: "flowchart TD\n->"}
		}), "Hint:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantErr(t, tt.call(context.Background(), clientOver(neverCalled(t)), "b1"), tt.want)
		})
	}
}

func TestShouldTryMindmapFallback_OnlyForMiroErrors(t *testing.T) {
	if shouldTryMindmapFallback(errConnectionLost) {
		t.Error("a lost connection says nothing about the item's type")
	}
}
