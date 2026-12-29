package miro

import (
	"net/http"
	"strings"
	"testing"
)

func TestGetComment_ReturnsTheWholeThread(t *testing.T) {
	client, _ := newFakeMiro(t, always(http.StatusOK, `{
		"id": "c1", "resolved": true,
		"position": {"type": "attached", "itemId": "77"},
		"messages": [
			{"id": "m1", "content": "Is this final?", "createdBy": {"id": "1", "name": "Ada"}},
			{"id": "m2", "content": "Yes"}
		]}`))

	got, err := client.GetComment(t.Context(), GetCommentArgs{BoardID: "b1", CommentID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "c1" || got.ItemID != "77" {
		t.Errorf("got thread %q on item %q, want c1 on 77", got.ID, got.ItemID)
	}
	if !got.Resolved {
		t.Error("the thread is resolved in Miro, but not here")
	}
	if len(got.Messages) != 2 || got.Messages[1].Content != "Yes" {
		t.Errorf("messages = %+v, want both in order", got.Messages)
	}
	if got.Message != "Comment thread with 2 message(s)" {
		t.Errorf("message = %q", got.Message)
	}
}

func TestCreateShape_UnknownColor(t *testing.T) {
	client := clientOver(neverCalled(t))
	_, err := client.CreateShape(t.Context(), CreateShapeArgs{BoardID: "b1", Shape: "rectangle", TextColor: "no-such-color"})
	wantErr(t, err, "text_color")
}

func TestApplyOptionalEnum_EmptyMeansLeaveOut(t *testing.T) {
	style := map[string]interface{}{}
	if err := applyOptionalEnum(style, shapeTextAlignField, ""); err != nil || len(style) != 0 {
		t.Errorf("got %v, %v; want an untouched style", style, err)
	}
}

func TestBuildItemURL_NeedsBothIDs(t *testing.T) {
	if got := BuildItemURL("", "1") + BuildItemURL("b1", ""); got != "" {
		t.Errorf("made the link %q out of half an address", got)
	}
}

func TestSVGLabel_ShortensLongText(t *testing.T) {
	long := "Agree on the opening hours for the summer and tell the front desk"
	if got, want := svgLabel("<p>"+long+"</p>"), long[:57]+"..."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := svgLabel(strings.Repeat("ø", 61)), strings.Repeat("ø", 57)+"..."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := svgLabel("<p>short</p>"); got != "short" {
		t.Errorf("got %q, want the text without its tags", got)
	}
}
