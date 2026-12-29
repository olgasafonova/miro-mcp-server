package evals

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixedSelector gives the same answer to every prompt.
type fixedSelector struct {
	tool string
	args map[string]interface{}
	err  error
}

func (s fixedSelector) SelectTool(string) (string, map[string]interface{}, error) {
	return s.tool, s.args, s.err
}

// writeSuites creates the named suite files in a new folder. All are empty but
// valid, except the one named broken.
func writeSuites(t *testing.T, names []string, broken string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		content := "{}"
		if name == broken {
			content = "{"
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func wantLoadError(t *testing.T, dir, text string) {
	t.Helper()
	if _, _, _, err := LoadAllEvals(dir); err == nil || !strings.Contains(err.Error(), text) {
		t.Errorf("error = %v, want %q", err, text)
	}
}

func TestLoadAllEvals_NamesTheFileThatFailed(t *testing.T) {
	names := []string{"tool_selection.json", "confusion_pairs.json", "argument_correctness.json"}
	wantLoadError(t, writeSuites(t, names, names[0]), "loading tool selection: parsing JSON")
	wantLoadError(t, writeSuites(t, names, names[1]), "loading confusion pairs: parsing JSON")
	wantLoadError(t, writeSuites(t, names, names[2]), "loading arguments: parsing JSON")
	wantLoadError(t, t.TempDir(), "reading file")
}

func TestEvaluateToolSelection_SelectorErrorIsAFailure(t *testing.T) {
	suite := &ToolSelectionSuite{Tests: []ToolSelectionTest{{ID: "t1", ExpectedTool: "miro_get_board"}}}

	// The right tool with an error still fails: the model did not answer.
	metrics, results := EvaluateToolSelection(suite, fixedSelector{tool: "miro_get_board", err: errors.New("timeout")})
	if metrics.PassedTests != 0 || metrics.FailedTests != 1 {
		t.Errorf("passed %d, failed %d; want 0 and 1", metrics.PassedTests, metrics.FailedTests)
	}
	if got := strings.Join(results[0].Errors, "; "); got != "selector error: timeout" {
		t.Errorf("errors = %q", got)
	}
}

func TestEvaluateConfusionPairs_WrongToolCountsAgainstBoth(t *testing.T) {
	suite := &ConfusionPairSuite{Pairs: []ConfusionPair{{
		Tools: []string{"miro_get_board", "miro_list_boards"},
		Tests: []ConfusionPairTest{{Prompt: "open the roadmap", ExpectedTool: "miro_get_board", Rationale: "one board"}},
	}}}

	metrics, _ := EvaluateConfusionPairs(suite, fixedSelector{tool: "miro_list_boards"})

	if metrics.FailedTests != 1 || metrics.ByCategory["miro_get_board vs miro_list_boards"].Failed != 1 {
		t.Errorf("the failure was not counted: %+v", metrics)
	}
	if metrics.ByTool["miro_get_board"].FalseNegatives != 1 || metrics.ByTool["miro_list_boards"].FalsePositives != 1 {
		t.Error("the expected tool needs a false negative and the chosen one a false positive")
	}
	want := "[miro_get_board vs miro_list_boards] open the roadmap: expected miro_get_board, got miro_list_boards (one board)"
	if len(metrics.FailedDetails) != 1 || metrics.FailedDetails[0] != want {
		t.Errorf("details = %q, want %q", metrics.FailedDetails, want)
	}
}

func TestEvaluateArguments_ExplainsEachFailure(t *testing.T) {
	test := ArgumentTest{ID: "a1", Tool: "miro_get_board", Prompt: "open it", ExpectedArgs: map[string]interface{}{"board_id": "b1"}}
	tests := []struct {
		name     string
		selector fixedSelector
		want     []string
	}{
		{"wrong value", fixedSelector{tool: "miro_get_board", args: map[string]interface{}{"board_id": "b2"}},
			[]string{"[a1] open it: board_id: expected b1, got b2"}},
		{"value left out", fixedSelector{tool: "miro_get_board"},
			[]string{"[a1] open it: missing: [board_id]"}},
		{"wrong tool", fixedSelector{tool: "miro_list_boards"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics, results := EvaluateArguments(&ArgumentSuite{Tests: []ArgumentTest{test}}, tt.selector)
			if metrics.FailedTests != 1 || results[0].Passed {
				t.Errorf("the test should fail: %+v", results[0])
			}
			if fmt.Sprint(metrics.FailedDetails) != fmt.Sprint(tt.want) {
				t.Errorf("details = %q, want %q", metrics.FailedDetails, tt.want)
			}
		})
	}
}

func TestCompareValues_TypesThatDiffer(t *testing.T) {
	tests := []struct {
		expected, actual interface{}
		want             bool
	}{
		{1.5, 1.5, true},
		{1.5, 2.5, false},
		{"2", 2.0, false},
		{[]interface{}{"a"}, []interface{}{"a", "b"}, false},
		{[]interface{}{"a"}, []interface{}{"b"}, false},
	}
	for _, tt := range tests {
		if got := compareValues(tt.expected, tt.actual); got != tt.want {
			t.Errorf("compareValues(%v, %v) = %v, want %v", tt.expected, tt.actual, got, tt.want)
		}
	}
}

func TestFormatMetrics_ShowsTheFirstTenFailures(t *testing.T) {
	metrics := &EvalMetrics{}
	for i := 1; i <= 12; i++ {
		metrics.FailedDetails = append(metrics.FailedDetails, fmt.Sprintf("failure %02d", i))
	}

	got := FormatMetrics(metrics, "suite")
	if !strings.Contains(got, "showing first 10 of 12") {
		t.Errorf("the total is missing:\n%s", got)
	}
	if n := strings.Count(got, "  - failure "); n != 10 {
		t.Errorf("lists %d failures, want 10:\n%s", n, got)
	}
	if got := FormatMetrics(&EvalMetrics{}, "suite"); strings.Contains(got, "Failed Tests") {
		t.Errorf("no failures, but the report has a section for them:\n%s", got)
	}
}
