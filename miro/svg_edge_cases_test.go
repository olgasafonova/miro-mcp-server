package miro

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// SVG documents people write by hand, and boards that don't map cleanly to SVG.

// svgElements parses a document that must be readable.
func svgElements(t *testing.T, body string) ([]svgElement, []SVGSkippedElement) {
	t.Helper()
	elements, skipped, err := parseSVGElements(`<svg>` + body + `</svg>`)
	if err != nil {
		t.Fatal(err)
	}
	return elements, skipped
}

func TestParseSVG_GroupTransforms(t *testing.T) {
	const box = `<rect x="0" y="0" width="10" height="10"/>`
	tests := []struct {
		name, group string
		x, y        float64
		skipped     int
	}{
		{"none", `<g>`, 5, 5, 0},
		{"one argument moves sideways", `<g transform="translate(100)">`, 105, 5, 0},
		{"two arguments", `<g transform="translate(100, 50)">`, 105, 55, 0},
		{"rotation is reported and ignored", `<g transform="rotate(45)">`, 5, 5, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			elements, skipped := svgElements(t, tt.group+box+`</g>`)
			if len(elements) != 1 {
				t.Fatalf("got %+v, want one box", elements)
			}
			if x, y := elements[0].x, elements[0].y; x != tt.x || y != tt.y {
				t.Errorf("the box is centered at %v,%v, want %v,%v", x, y, tt.x, tt.y)
			}
			if len(skipped) != tt.skipped {
				t.Errorf("skipped %+v, want %d", skipped, tt.skipped)
			}
		})
	}
}

func TestParseSVG_PolygonWithBadNumbers(t *testing.T) {
	elements, skipped := svgElements(t, `<polygon points="0,0 ten,0 5,10"/>`)

	if len(elements) != 0 || len(skipped) != 1 {
		t.Errorf("got %+v and skipped %+v, want the polygon skipped", elements, skipped)
	}
}

func TestParseSVG_TextInsideText(t *testing.T) {
	elements, _ := svgElements(t, `<text>outer<text>inner</text></text>`)

	if len(elements) != 1 || elements[0].text != "inner" {
		t.Errorf("got %+v, want the inner text once", elements)
	}
}

func TestCreateFromSVG_ShapeKindAndFill(t *testing.T) {
	c, fake := newFakeMiro(t, always(http.StatusOK, `{"id":"1"}`))

	_, err := c.CreateFromSVG(context.Background(), CreateFromSVGArgs{BoardID: "b1", SVG: `<svg>
		<polygon points="0,0 10,0 5,10" fill="#ff0000"/>
		<rect width="10" height="10" rx="3" fill="none"/>
		<rect width="10" height="10" data-type="sticky" data-content="note" fill="#ff0000"/>
	</svg>`})
	if err != nil {
		t.Fatal(err)
	}

	sent := fake.requests()
	if len(sent) != 3 {
		t.Fatalf("sent %d requests, want 3", len(sent))
	}
	if kind, fill := dig(sent[0].body, "data.shape"), dig(sent[0].body, "style.fillColor"); kind != "triangle" || fill != "#ff0000" {
		t.Errorf("polygon became %v filled %v, want a red triangle", kind, fill)
	}
	if kind, fill := dig(sent[1].body, "data.shape"), dig(sent[1].body, "style.fillColor"); kind != "round_rectangle" || fill != nil {
		t.Errorf("rounded rect became %v filled %v, want round_rectangle without a fill", kind, fill)
	}
}

func TestSVGStickyColor_DropsWhatStickiesReject(t *testing.T) {
	for fill, want := range map[string]string{"": "", "none": "", "#ff0000": "", "yellow": "yellow"} {
		if got := svgStickyColor(fill); got != want {
			t.Errorf("fill %q became %q, want %q", fill, got, want)
		}
	}
}

func TestCreateFromSVG_ReportsWhatLandedBeforeAFailure(t *testing.T) {
	c, _ := newFakeMiro(t, refusing("/connectors"))

	got, err := c.CreateFromSVG(context.Background(), CreateFromSVGArgs{BoardID: "b1", SVG: `<svg>
		<rect id="a" width="10" height="10"/><rect id="b" x="50" width="10" height="10"/>
		<line data-start="a" data-end="b"/>
	</svg>`})

	wantErr(t, err, "refused")
	if len(got.Created) != 2 {
		t.Errorf("reported %d created items, want the 2 boxes that are on the board", len(got.Created))
	}
}

func TestUpdateFromSVG_ReplacesTheText(t *testing.T) {
	c, fake := newFakeMiro(t, always(http.StatusOK, `{"id":"7"}`))

	_, err := c.UpdateFromSVG(context.Background(), UpdateFromSVGArgs{BoardID: "b1",
		SVG: `<svg><rect data-miro-id="7" width="10" height="10" data-content="new text"/></svg>`})
	if err != nil {
		t.Fatal(err)
	}

	if got := dig(fake.only(t).body, "data.content"); got != "new text" {
		t.Errorf("content is %v, want the new text", got)
	}
}

func TestUpdateFromSVG_ReportsWhatLandedBeforeAFailure(t *testing.T) {
	c, _ := newFakeMiro(t, refusing("/shapes"))

	got, err := c.UpdateFromSVG(context.Background(), UpdateFromSVGArgs{BoardID: "b1",
		SVG: `<svg><rect data-miro-id="7" width="10" height="10"/><rect width="10" height="10"/></svg>`})

	wantErr(t, err, "create pass failed after 0 item(s)")
	if len(got.Updated) != 1 {
		t.Errorf("reported %d updated items, want the one that was updated", len(got.Updated))
	}
}

func TestReadBoardSVG_EmptyBoard(t *testing.T) {
	c, _ := newFakeMiro(t, always(http.StatusOK, `{"data":[]}`))

	got, err := c.ReadBoardSVG(context.Background(), ReadBoardSVGArgs{BoardID: "b1"})
	if err != nil {
		t.Fatal(err)
	}
	if want := `viewBox="-20.0 -20.0 140.0 140.0"`; !strings.Contains(got.SVG, want) {
		t.Errorf("got %s, want a blank canvas with %s", got.SVG, want)
	}
}

func TestReadBoardSVG_CountsItemsItCannotDraw(t *testing.T) {
	c, _ := newFakeMiro(t, func(r sentRequest) (int, string) {
		if strings.HasSuffix(r.path, "/items") {
			return http.StatusOK, `{"data":[
				{"id":"1","type":"shape","position":{"x":0,"y":0},"geometry":{"width":10,"height":10}},
				{"id":"2","type":"embed","position":{"x":0,"y":0},"geometry":{"width":10,"height":10}}]}`
		}
		return http.StatusOK, `{"data":[]}`
	})

	got, err := c.ReadBoardSVG(context.Background(), ReadBoardSVGArgs{BoardID: "b1"})
	if err != nil {
		t.Fatal(err)
	}
	if got.ItemCount != 1 || got.Skipped != 1 {
		t.Errorf("drew %d and skipped %d, want 1 and 1", got.ItemCount, got.Skipped)
	}
}

func TestRenderSVGConnectors(t *testing.T) {
	items := map[string]ItemSummary{"a": {X: 0, Y: 0}, "b": {X: 100, Y: 50}}
	var svg strings.Builder

	renderSVGConnectors(&svg, []ConnectorSummary{
		{ID: "c1", StartItemID: "a", EndItemID: "b", Caption: "yes & no"},
		{ID: "c2", StartItemID: "a", EndItemID: "off the board"},
	}, items)

	got := svg.String()
	for _, want := range []string{
		`<line x1="0.0" y1="0.0" x2="100.0" y2="50.0" stroke="#555" data-miro-id="c1"`,
		`x="50.0" y="21.0"`, // the caption sits just above the middle
		`yes &amp; no`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "c2") {
		t.Errorf("drew a connector with an unknown end: %s", got)
	}
}

func TestReadFrameSVG_NamesTheStepThatFailed(t *testing.T) {
	read := func(answer func(sentRequest) (int, string)) error {
		c, _ := newFakeMiro(t, answer)
		_, err := c.ReadBoardSVG(context.Background(), ReadBoardSVGArgs{BoardID: "b1", FrameID: "7"})
		return err
	}

	wantErr(t, read(always(http.StatusBadRequest, "{}")), "failed to get frame")
	wantErr(t, read(refusing("/items")), "failed to list frame items")
}
