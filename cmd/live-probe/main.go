// Command live-probe re-issues suspected-but-undocumented Miro API paths and
// reports status drift as Markdown.
//
// Usage:
//
//	MIRO_ACCESS_TOKEN=... go run ./cmd/live-probe <probe-watchlist.json>
//
// Why this exists: the spec baseline (synced from miroapp/api-clients) omits
// endpoints Miro actually ships. Comments answered a plain PAT for weeks while
// carrying zero operations in the spec, and work was wrongly deferred on the
// spec's word alone (bead 7rh). So "absent from spec" is never recorded as
// "absent from API" without a live probe; this command is that probe.
//
// Each watchlist entry records the last verified status (known_status). A
// 400 to 200 flip means a gated route went live; a 404 to anything flip means
// a hosted-only surface reached public REST.
//
// Exit codes: 0 all statuses match, 1 a probe drifted (the api-tracking
// workflow files an issue), 2 configuration or transport error (missing
// token, no board to probe against, unreadable watchlist, unreachable API).
//
// Path placeholders resolved at run time:
//
//	{board_id}  MIRO_PROBE_BOARD_ID, or the first board the token can see
//	{team_id}   the token's team, from GET /v1/oauth-token
//	{table_id}  the first data table on the probe board (entry skipped if none)
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// apiRoot is where the probes go. Tests point it at a local server.
var apiRoot = "https://api.miro.com"

type probe struct {
	Name        string  `json:"name"`
	Method      string  `json:"method"`
	Path        apiPath `json:"path"`
	KnownStatus int     `json:"known_status"`
	Signal      string  `json:"signal"`
}

type result struct {
	probe
	live    int
	skipped bool
}

func (r result) drifted() bool { return !r.skipped && r.live != r.KnownStatus }

// apiPath is a request path relative to the Miro API root, such as
// /v2/boards/{board_id}/sections before substitution.
type apiPath string

func (a apiPath) on(root string) string { return root + string(a) }

type prober struct {
	client *http.Client
	token  string
	root   string
}

func (p *prober) get(path apiPath) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, path.on(p.root), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+p.token)
	return p.client.Do(req)
}

// status issues an authenticated GET and returns the status code alone. The
// body is ignored: the watchlist tracks route existence and gating, and the
// status code carries that whole signal.
func (p *prober) status(path apiPath) (int, error) {
	resp, err := p.get(path)
	if err != nil {
		return 0, err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}

// fetchJSON decodes a JSON document into out; false on any error or non-2xx.
func (p *prober) fetchJSON(path apiPath, out any) bool {
	resp, err := p.get(path)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return false
	}
	return json.NewDecoder(resp.Body).Decode(out) == nil
}

type idList struct {
	Data []struct {
		ID flexID `json:"id"`
	} `json:"data"`
}

func (p *prober) firstID(path apiPath) string {
	var list idList
	if p.fetchJSON(path, &list) && len(list.Data) > 0 {
		return list.Data[0].ID.String()
	}
	return ""
}

func (p *prober) teamID() string {
	var info struct {
		Team struct {
			ID flexID `json:"id"`
		} `json:"team"`
	}
	if p.fetchJSON("/v1/oauth-token", &info) {
		return info.Team.ID.String()
	}
	return ""
}

// placeholder pairs, in the order the paths are filled.
type placeholder struct{ key, value string }

// substitute fills path placeholders; false when a needed value is missing.
func substitute(path apiPath, values []placeholder) (apiPath, bool) {
	for _, ph := range values {
		token := "{" + ph.key + "}"
		if !strings.Contains(string(path), token) {
			continue
		}
		if ph.value == "" {
			return "", false
		}
		path = apiPath(strings.ReplaceAll(string(path), token, ph.value))
	}
	return path, true
}

// runProbes probes every resolvable entry concurrently and returns results in
// watchlist order.
func (p *prober) runProbes(probes []probe, values []placeholder) ([]result, error) {
	results := make([]result, len(probes))
	paths := make([]apiPath, len(probes))
	for i, pr := range probes {
		results[i].probe = pr
		paths[i], results[i].skipped = resolve(pr.Path, values)
	}
	errs := p.probeAll(results, paths)
	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("probe %q: %w", results[i].Name, err)
		}
	}
	return results, nil
}

// resolve fills a probe path; skipped is true when a placeholder is missing.
func resolve(path apiPath, values []placeholder) (resolved apiPath, skipped bool) {
	resolved, ok := substitute(path, values)
	return resolved, !ok
}

// probeAll fills results[i].live for every unskipped entry, in parallel.
func (p *prober) probeAll(results []result, paths []apiPath) []error {
	errs := make([]error, len(results))
	var wg sync.WaitGroup
	for i := range results {
		if results[i].skipped {
			continue
		}
		wg.Go(func() { results[i].live, errs[i] = p.status(paths[i]) })
	}
	wg.Wait()
	return errs
}

func writeReport(w io.Writer, results []result) {
	fmt.Fprint(w, "## Live probe report\n\n")
	writeDrift(w, results)
	fmt.Fprint(w, "### All probes\n\n| Probe | Path | Known | Live | Drift |\n|-------|------|-------|------|-------|\n")
	writeRows(w, results, false)
	writeRows(w, results, true)
	fmt.Fprint(w, "\n_A probe that drifted means a route the OpenAPI spec does not document "+
		"changed behavior. Verify by hand, then update `known_status` in "+
		"`api-tracking/probe-watchlist.json` (and file a tool bead if it went live)._\n")
}

// writeRows writes the table rows for the probes that ran, or for the
// skipped ones; skipped probes come last.
func writeRows(w io.Writer, results []result, skipped bool) {
	for _, r := range results {
		if r.skipped == skipped {
			fmt.Fprintln(w, row(r))
		}
	}
}

func row(r result) string {
	if r.skipped {
		return fmt.Sprintf("| %s | `%s` | %d | skipped | — |", r.Name, r.Path, r.KnownStatus)
	}
	return fmt.Sprintf("| %s | `%s` | %d | %d | %s |", r.Name, r.Path, r.KnownStatus, r.live, driftMark(r))
}

func writeDrift(w io.Writer, results []result) {
	if !anyDrift(results) {
		return
	}
	fmt.Fprint(w, "### Drift detected — the API moved where the spec is silent\n\n")
	for _, r := range results {
		if r.drifted() {
			fmt.Fprintf(w, "- **%s**: `%s %s` answered **%d** (was %d). %s\n", r.Name, r.Method, r.Path, r.live, r.KnownStatus, r.Signal)
		}
	}
	fmt.Fprintln(w)
}

func driftMark(r result) string {
	if r.drifted() {
		return "**YES**"
	}
	return "no"
}

func anyDrift(results []result) bool {
	for _, r := range results {
		if r.drifted() {
			return true
		}
	}
	return false
}

func loadWatchlist(path string) ([]probe, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G703: watchlist path is the operator's own CLI argument
	if err != nil {
		return nil, err
	}
	var watchlist struct {
		Probes []probe `json:"probes"`
	}
	if err := json.Unmarshal(data, &watchlist); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return watchlist.Probes, nil
}

// placeholders resolves {board_id}, {team_id} and {table_id}.
func (p *prober) placeholders() ([]placeholder, error) {
	boardID := strings.TrimSpace(os.Getenv("MIRO_PROBE_BOARD_ID"))
	if boardID == "" {
		boardID = p.firstID("/v2/boards?limit=1")
	}
	if boardID == "" {
		return nil, errors.New("no board to probe against (token sees no boards and MIRO_PROBE_BOARD_ID is unset)")
	}
	return []placeholder{
		{"board_id", boardID},
		{"team_id", p.teamID()},
		{"table_id", p.firstID(apiPath("/v2/boards/" + boardID + "/data_table_formats"))},
	}, nil
}

// probeWatchlist runs the whole probe; any error is a configuration or
// transport error.
func probeWatchlist(args []string) ([]result, error) {
	if len(args) != 1 {
		return nil, errors.New("usage: live-probe <probe-watchlist.json>")
	}
	token := strings.TrimSpace(os.Getenv("MIRO_ACCESS_TOKEN"))
	if token == "" {
		return nil, errors.New("MIRO_ACCESS_TOKEN is not set; live probes need a token")
	}
	probes, err := loadWatchlist(args[0])
	if err != nil {
		return nil, err
	}
	p := &prober{client: &http.Client{Timeout: 30 * time.Second}, token: token, root: apiRoot}
	values, err := p.placeholders()
	if err != nil {
		return nil, err
	}
	return p.runProbes(probes, values)
}

func run(args []string, stdout, stderr io.Writer) int {
	results, err := probeWatchlist(args)
	if err != nil {
		fmt.Fprintln(stderr, "live-probe:", err)
		return 2
	}
	writeReport(stdout, results)
	if anyDrift(results) {
		return 1
	}
	return 0
}

// exit ends the process. Tests replace it so that they can call main.
var exit = os.Exit

func main() {
	exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// flexID accepts an id sent as a JSON string or a JSON number. Numbers keep
// their literal text: Miro team ids exceed float64 precision.
type flexID string

func (f *flexID) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = flexID(s)
		return nil
	}
	if string(b) != "null" {
		*f = flexID(b)
	}
	return nil
}

func (f flexID) String() string { return string(f) }
