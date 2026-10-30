package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinDestructuringKeepsComponentCallsAsTargetedGaps avoids inventing componentN value slots.
func TestKotlinDestructuringKeepsComponentCallsAsTargetedGaps(t *testing.T) {
	const source = "fun caller() { val (first, second) = pair(); sink(second) }"
	facts, err := NewKotlinExtractor().SourceOperationSpans("destructuring.kt", []byte(source))
	if err != nil {
		t.Fatal(err)
	}

	var targets []string
	for _, fact := range facts {
		for _, gap := range fact.BindingGapFacts {
			if gap.Reason == basetypes.SourceGapComponentCalls {
				targets = append(targets, gap.Target.Text)
			}
		}
		for _, result := range fact.Results {
			if len(result.ValuePath) != 0 {
				t.Fatalf("Kotlin componentN semantics were reported as a literal projection: %+v", result)
			}
		}
	}
	if len(targets) != 2 || targets[0] != "first" || targets[1] != "second" {
		t.Fatalf("destructuring gap targets=%v, want [first second]; operations=%+v", targets, facts)
	}
}
