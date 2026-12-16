package miro

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newFakeCardBoard serves one page of /items holding the given raw items, in
// the wire shape Miro uses: cards and app cards carry data.title and
// data.description, never data.content.
func newFakeCardBoard(t *testing.T, items []map[string]any) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": items, "size": len(items)})
	}))
	t.Cleanup(server.Close)
	return server
}

func cardItem(id, itemType, title, description string) map[string]any {
	return map[string]any{
		"id":       id,
		"type":     itemType,
		"position": map[string]any{"x": 10.0, "y": 20.0},
		"data":     map[string]any{"title": title, "description": description},
	}
}

// cardBoard is a board where only cards hold the search terms: a sticky that
// mentions neither, a card whose title says "Roadmap review", an app card
// whose description mentions "migration", and a card that matches nothing.
var cardBoard = []map[string]any{
	{
		"id":   "sticky1",
		"type": "sticky_note",
		"data": map[string]any{"content": "ordinary sticky"},
	},
	cardItem("card-title", "card", "Roadmap review", "Agenda for Thursday"),
	cardItem("appcard-desc", "app_card", "Q1 task", "Plan the database migration before the freeze"),
	cardItem("card-miss", "card", "Hiring plan", "Two backend roles"),
	cardItem("card-untitled", "card", "", "Untitled card about the offsite"),
}

// Regression (bead miro-mcp-server-1ky): match looked at ItemSummary.Content
// alone, and cards keep their body text in data.description, which was never
// parsed. A word that appeared only in a card's description came back as
// "No items found".
func TestSearchBoard_MatchesCardDescription(t *testing.T) {
	server := newFakeCardBoard(t, cardBoard)
	res := searchFor(t, newTestClientWithServer(server.URL), "MIGRATION", 0)

	assertSearch(t, res, searchWant{count: 1, scanned: len(cardBoard), truncated: false})
	if res.Count != 1 {
		t.Fatalf("no match to inspect")
	}
	m := res.Matches[0]
	if m.ID != "appcard-desc" || m.Type != "app_card" {
		t.Errorf("matched %s %q, want app_card appcard-desc", m.Type, m.ID)
	}
	if m.Content != "Q1 task" {
		t.Errorf("Content = %q, want the card title so the match names the card", m.Content)
	}
	if m.Snippet != "Plan the database migration before the freeze" {
		t.Errorf("Snippet = %q, want it taken from the description", m.Snippet)
	}
}

// A card with no title still matches on its description, and its Content
// falls back to the description so the match is not blank.
func TestSearchBoard_UntitledCardFallsBackToDescription(t *testing.T) {
	server := newFakeCardBoard(t, cardBoard)
	res := searchFor(t, newTestClientWithServer(server.URL), "offsite", 0)

	if res.Count != 1 {
		t.Fatalf("Count = %d, want 1", res.Count)
	}
	if got := res.Matches[0].Content; got != "Untitled card about the offsite" {
		t.Errorf("Content = %q, want the description", got)
	}
}

func TestSearchBoard_MatchesCardTitle(t *testing.T) {
	server := newFakeCardBoard(t, cardBoard)
	res := searchFor(t, newTestClientWithServer(server.URL), "roadmap", 0)

	if res.Count != 1 {
		t.Fatalf("Count = %d, want 1", res.Count)
	}
	want := ItemMatch{ID: "card-title", Type: "card", Content: "Roadmap review", Snippet: "Roadmap review", X: 10, Y: 20}
	if got := res.Matches[0]; got != want {
		t.Errorf("match = %+v, want %+v", got, want)
	}
}

// A query that is in no card's title or description must not match any card,
// and the absence claim must still cover the whole board.
func TestSearchBoard_NonMatchingCardIsNotReturned(t *testing.T) {
	server := newFakeCardBoard(t, cardBoard)
	res := searchFor(t, newTestClientWithServer(server.URL), "budget", 0)

	assertSearch(t, res, searchWant{count: 0, scanned: len(cardBoard), truncated: false})
}
