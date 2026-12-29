package desirepath

import (
	"fmt"
	"testing"
)

func TestNewLogger_WithoutALimitKeeps500Events(t *testing.T) {
	logger := NewLogger(Config{Enabled: true}, nil)
	for range 501 {
		logger.Log(Event{Tool: "miro_get_board"})
	}
	if got := logger.Report().TotalEvents; got != 500 {
		t.Errorf("kept %d events, want 500", got)
	}
}

func TestTopPatterns_MostFrequentFirst(t *testing.T) {
	counts := map[patternKey]*PatternSummary{}
	for i := 1; i <= 12; i++ {
		tool := fmt.Sprintf("tool%d", i)
		counts[patternKey{tool: tool}] = &PatternSummary{Tool: tool, Count: i}
	}

	got := topPatterns(counts, 10)
	if len(got) != 10 {
		t.Fatalf("got %d patterns, want 10", len(got))
	}
	for i, p := range got {
		if want := 12 - i; p.Count != want {
			t.Errorf("position %d has count %d, want %d", i, p.Count, want)
		}
	}
}

func TestNormalizers_LeaveOtherValuesAlone(t *testing.T) {
	// Camel case is about names; a value that looks like it is not touched.
	if got, result := (&CamelToSnakeNormalizer{}).Normalize("boardId", "someValue"); got != "someValue" || result.Changed {
		t.Errorf("camel case changed a value: %v, %+v", got, result)
	}
	boolean := NewBooleanCoercionNormalizer(map[string]bool{"dry_run": true})
	if got, result := boolean.Normalize("dry_run", "maybe"); got != "maybe" || result.Changed {
		t.Errorf("%q is not a boolean, but it became %v (%+v)", "maybe", got, result)
	}
}
