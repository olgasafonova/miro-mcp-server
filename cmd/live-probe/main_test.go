package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSubstitute(t *testing.T) {
	values := []placeholder{{"board_id", "b1"}, {"team_id", ""}}
	if got, ok := substitute("/v2/boards/{board_id}/x", values); !ok || got != "/v2/boards/b1/x" {
		t.Errorf("board path = %q, %v", got, ok)
	}
	if _, ok := substitute("/v2/teams/{team_id}/spaces", values); ok {
		t.Error("team path resolved with an empty team id")
	}
	if got, ok := substitute("/v2/spaces", values); !ok || got != "/v2/spaces" {
		t.Errorf("plain path = %q, %v", got, ok)
	}
}

func TestRunProbesReportsDriftInWatchlistOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/sections") {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	p := &prober{client: srv.Client(), token: "tok", root: srv.URL}
	probes := []probe{
		{Name: "sections", Method: "GET", Path: "/v2/boards/{board_id}/sections", KnownStatus: 400, Signal: "went live."},
		{Name: "spaces", Method: "GET", Path: "/v2/spaces", KnownStatus: 404},
		{Name: "rows", Method: "GET", Path: "/v2/boards/{board_id}/data_table_formats/{table_id}/rows", KnownStatus: 404},
	}
	results, err := p.runProbes(probes, []placeholder{{"board_id", "b1"}, {"table_id", ""}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	writeReport(&out, results)
	report := out.String()
	for _, want := range []string{
		"- **sections**: `GET /v2/boards/{board_id}/sections` answered **200** (was 400). went live.",
		"| sections | `/v2/boards/{board_id}/sections` | 400 | 200 | **YES** |\n| spaces | `/v2/spaces` | 404 | 404 | no |\n| rows |",
		"| 404 | skipped | — |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q\n---\n%s", want, report)
		}
	}
}

func TestRunProbesTransportErrorIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close() // closed server: every request fails at the transport
	p := &prober{client: http.DefaultClient, token: "tok", root: srv.URL}
	if _, err := p.runProbes([]probe{{Name: "x", Path: "/v2/spaces"}}, nil); err == nil {
		t.Error("want an error when the API cannot be reached")
	}
}

func TestFlexID(t *testing.T) {
	for in, want := range map[string]string{
		`{"data":[{"id":"uXjVabc="}]}`:          "uXjVabc=",
		`{"data":[{"id":3458764517517852417}]}`: "3458764517517852417",
	} {
		var list idList
		if err := json.Unmarshal([]byte(in), &list); err != nil {
			t.Fatal(err)
		}
		if got := list.Data[0].ID.String(); got != want {
			t.Errorf("id = %q, want %q", got, want)
		}
	}
}
