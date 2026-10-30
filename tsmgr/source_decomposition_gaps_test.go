package tsmgr

import (
	"github.com/winezer0/parser/basetypes"
	"slices"
	"testing"
)

// TestExecutableDecompositionGaps prevents implicit component calls from masquerading as literal projections.
func TestExecutableDecompositionGaps(t *testing.T) {
	for _, test := range []struct{ extension, source, gap string }{
		{".kt", "fun f(){val (a,b)=pair();sink(b)}", basetypes.SourceGapComponentCalls},
		{".cpp", "void f(){auto [a,b]=pair();sink(b);}", basetypes.SourceGapStructuredBinding},
	} {
		t.Run(test.extension, func(t *testing.T) {
			found := false
			for _, operation := range sourceBindingFacts(t, test.extension, test.source) {
				found = found || slices.Contains(operation.BindingGaps, test.gap)
				for _, result := range operation.Results {
					if len(result.ValuePath) != 0 {
						t.Fatal("executable decomposition acquired a literal projection")
					}
				}
			}
			if !found {
				t.Fatalf("missing explicit gap %s", test.gap)
			}
		})
	}
}

// TestPythonSequenceProjectionGaps identifies unsupported starred shapes without inventing partial paths.
func TestPythonSequenceProjectionGaps(t *testing.T) {
	for _, test := range []struct{ name, source, target string }{
		{"starred return", "def f():\n return (value, *other)\n", "*other"},
		{"starred target", "def f():\n first, *rest = pair()\n", "*rest"},
	} {
		t.Run(test.name, func(t *testing.T) {
			found := false
			for _, operation := range sourceBindingFacts(t, ".py", test.source) {
				for _, fact := range operation.BindingGapFacts {
					if fact.Reason == basetypes.SourceGapSequenceProjection && fact.Target.Text == test.target {
						found = true
					}
				}
				if len(operation.ProjectedReturns) != 0 {
					t.Fatalf("starred shape acquired a partial return projection: %+v", operation.ProjectedReturns)
				}
				for _, result := range operation.Results {
					if len(result.ValuePath) != 0 {
						t.Fatalf("starred target acquired a partial result path: %+v", result)
					}
				}
			}
			if !found {
				t.Fatalf("missing exact sequence projection gap for %q: %+v", test.target, sourceBindingFacts(t, ".py", test.source))
			}
		})
	}

	for _, operation := range sourceBindingFacts(t, ".py", "def f():\n return ('safe', (other, value))\ndef g():\n first, (second, third) = f()\n") {
		if slices.Contains(operation.BindingGaps, basetypes.SourceGapSequenceProjection) {
			t.Fatalf("fixed nested projection acquired an unsupported-shape gap: %+v", operation.BindingGapFacts)
		}
	}
}
