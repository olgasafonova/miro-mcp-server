package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const probeToken = "tok"

const watchlistFixture = `{"probes": [
  {"name": "sections", "method": "GET", "path": "/v2/boards/{board_id}/sections", "known_status": 404, "signal": "went live."},
  {"name": "team", "method": "GET", "path": "/v2/teams/{team_id}/spaces", "known_status": 404},
  {"name": "rows", "method": "GET", "path": "/v2/boards/{board_id}/data_table_formats/{table_id}/rows", "known_status": 404}
]}`

// fakeAPI answers the given paths with 200 and their body, and every other
// path with 404. The probes and the environment point at it.
func fakeAPI(t *testing.T, bodies map[string]string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := bodies[r.URL.Path]
		if !ok || r.Header.Get("Authorization") != "Bearer "+probeToken {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	pointAt(t, srv.URL)
}

func pointAt(t *testing.T, root string) {
	t.Helper()
	saved := apiRoot
	apiRoot = root
	t.Cleanup(func() { apiRoot = saved })
	t.Setenv("MIRO_ACCESS_TOKEN", probeToken)
	t.Setenv("MIRO_PROBE_BOARD_ID", "")
}

func watchlist(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "watchlist.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRun_FillsPathsFromTheAccount(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/v2/boards":                       `{"data": [{"id": "b1"}]}`,
		"/v1/oauth-token":                  `{"team": {"id": 3458764517517852417}}`,
		"/v2/boards/b1/data_table_formats": `{"data": [{"id": "t1"}]}`,
	})

	var out, errOut bytes.Buffer
	if code := run([]string{watchlist(t, watchlistFixture)}, &out, &errOut); code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr %q)", code, errOut.String())
	}
	if strings.Contains(out.String(), "skipped") || strings.Contains(out.String(), "Drift detected") {
		t.Errorf("every probe should have run and matched:\n%s", out.String())
	}
}

func TestRun_DriftExitsOne(t *testing.T) {
	fakeAPI(t, map[string]string{"/v2/boards/mine/sections": `{}`})
	t.Setenv("MIRO_PROBE_BOARD_ID", "mine")

	var out, errOut bytes.Buffer
	if code := run([]string{watchlist(t, watchlistFixture)}, &out, &errOut); code != 1 {
		t.Fatalf("exit code = %d, want 1 (stderr %q)", code, errOut.String())
	}
	for _, want := range []string{
		"answered **200** (was 404). went live.",
		"| team | `/v2/teams/{team_id}/spaces` | 404 | skipped |", // the account shows no team
		"/rows` | 404 | skipped |",                                // and the board has no table
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
}

func TestRun_ProblemsExitTwo(t *testing.T) {
	good := watchlist(t, watchlistFixture)
	tests := []struct {
		name  string
		args  []string
		token string
		want  string
	}{
		{"no watchlist given", nil, probeToken, "usage"},
		{"no token", []string{good}, "", "MIRO_ACCESS_TOKEN is not set"},
		{"no such file", []string{good + ".missing"}, probeToken, "no such file"},
		{"not JSON", []string{watchlist(t, "{")}, probeToken, "watchlist.json"},
		{"no board to probe", []string{good}, probeToken, "no board to probe against"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeAPI(t, nil)
			t.Setenv("MIRO_ACCESS_TOKEN", tt.token)

			var out, errOut bytes.Buffer
			if code := run(tt.args, &out, &errOut); code != 2 {
				t.Errorf("exit code = %d, want 2", code)
			}
			if !strings.Contains(errOut.String(), tt.want) || out.Len() != 0 {
				t.Errorf("stderr %q, stdout %q; want %q and no report", errOut.String(), out.String(), tt.want)
			}
		})
	}
}

func TestProber_UnreachableOrMalformedAddress(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	for _, root := range []string{srv.URL, "http://bad host"} {
		p := &prober{client: http.DefaultClient, token: probeToken, root: root}
		if _, err := p.status("/v2/spaces"); err == nil {
			t.Errorf("status(%s) hid the failure", root)
		}
		if id := p.firstID("/v2/boards"); id != "" {
			t.Errorf("firstID(%s) = %q from a server that never answered", root, id)
		}
	}
}

func TestFlexID_BrokenStringIsAnError(t *testing.T) {
	var id flexID
	if err := id.UnmarshalJSON([]byte(`"open`)); err == nil {
		t.Errorf("accepted a broken string as %q", id)
	}
	if err := json.Unmarshal([]byte("null"), &id); err != nil || id != "" {
		t.Errorf("null gave %q, %v; want an empty id", id, err)
	}
}

func TestMain_ExitsWithTheResultOfRun(t *testing.T) {
	savedArgs := os.Args
	os.Args = []string{"live-probe"}
	got := -1
	exit = func(code int) { got = code }
	t.Cleanup(func() { os.Args, exit = savedArgs, os.Exit })

	main()
	if got != 2 {
		t.Errorf("exit code = %d, want 2 without a watchlist", got)
	}
}
