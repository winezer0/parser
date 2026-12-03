package golang

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestReviewReturnedReassignedParameter prevents killed input values being resurrected by a summary.
func TestReviewReturnedReassignedParameter(t *testing.T) {
	const source = `package sample
type Item struct{ F string }
func sink(string) {}
func makeN(input string) Item {
 input = "safe"
 return Item{F: input}
}
func run(
 input string,
) {
 value := makeN(input)
 sink(value.F)
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		got := goReadValueSourcesAt(result, 12)
		if hasGoReadSourceLine(got, 9) {
			t.Errorf("full=%t overwritten argument incorrectly reaches returned field: %+v", full, got)
		}
	}
}

// TestReviewRangeDoesNotAliasIndependentElements prevents read-only iteration from joining allocations.
func TestReviewRangeDoesNotAliasIndependentElements(t *testing.T) {
	const source = `package sample
type Item struct{ F string }
func sink(string) {}
func run(first, second string) {
 a := &Item{F:first}
 b := &Item{F:second}
 values := []*Item{a,b}
 for _, item := range values { sink(item.F) }
 sink(a.F)
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		got := goReadValueSourcesAt(result, 9)
		if hasGoReadSourceLine(got, 6) {
			t.Errorf("full=%t independent b field contaminates a after read-only range: %+v", full, got)
		}
	}
}

// TestReviewShadowedFunctionReturn prevents unknown callbacks borrowing a same-name function body.
func TestReviewShadowedFunctionReturn(t *testing.T) {
	const source = `package sample
type Item struct{ F string }
func sink(string) {}
func makeN(input string) Item { return Item{F:input} }
func run(
 input string,
 makeN func(string) Item,
) {
 value := makeN(input)
 sink(value.F)
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		got := goReadValueSourcesAt(result, 10)
		if hasGoReadSourceLine(got, 6) {
			t.Errorf("full=%t shadowed unknown callback incorrectly uses top-level return: %+v", full, got)
		}
	}
}

// TestGoReturnSummaryRejectsIncrementedParameters covers mutation without an assignment statement.
func TestGoReturnSummaryRejectsIncrementedParameters(t *testing.T) {
	for _, operator := range []string{"++", "--"} {
		for _, full := range []bool{false, true} {
			source := fmt.Sprintf(`package sample
type Item struct{ F int }
func sink(int) {}
func makeN(input int) Item { input%s; return Item{F:input} }
func run(
 input int,
) {
 value := makeN(input)
 sink(value.F)
}`, operator)
			result := extractLexicalFlow(t, source, full)
			if got := goReadValueSourcesAt(result, 9); hasGoReadSourceLine(got, 6) {
				t.Fatalf("full=%t %s retained unmodified argument: %+v", full, operator, got)
			}
		}
	}
}

// TestGoReturnSummaryEvaluatesArgumentsBeforeBindingTargets checks nested lexical shadowing at the callsite.
func TestGoReturnSummaryEvaluatesArgumentsBeforeBindingTargets(t *testing.T) {
	const source = `package sample
type Item struct{ F string }
func sink(string) {}
func makeN(input string) Item { return Item{F:input} }
func run(
 input string,
) {
 {
  input := makeN(input)
  sink(input.F)
 }
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		if got := goReadValueSourcesAt(result, 10); !reflect.DeepEqual(got, []goReadValueSource{{line: 6, candidate: true}}) {
			t.Fatalf("full=%t RHS used new LHS binding: %+v", full, got)
		}
	}
}

// TestGoReturnSummaryMutationBoundaries requires an unchanged parameter, not just lexical occupancy.
func TestGoReturnSummaryMutationBoundaries(t *testing.T) {
	for _, test := range []struct {
		name, body string
		unchanged  bool
	}{
		{"direct", `return Item{F:input}`, true},
		{"conditional write", `if flag { input = "safe" }; return Item{F:input}`, false},
		{"parallel write", `input, flag = "safe", false; return Item{F:input}`, false},
		{"reuse in short declaration", `input, other := "safe", true; _ = other; return Item{F:input}`, false},
		{"range assignment", `for _, input = range []string{"safe"} {}; return Item{F:input}`, false},
		{"address escape", `p := &input; *p = "safe"; return Item{F:input}`, false},
		{"captured write", `func(){ input = "safe" }(); return Item{F:input}`, false},
		{"inner shadow", `{ input := "safe"; _ = input }; return Item{F:input}`, true},
		{"closure shadow", `func(input string){ input = "safe" }("x"); return Item{F:input}`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := fmt.Sprintf(`package sample
type Item struct{ F string }
func sink(string) {}
func makeN(input string, flag bool) Item { %s }
func run(
 input string,
) {
 value := makeN(input, true)
 sink(value.F)
}`, test.body)
			for _, full := range []bool{false, true} {
				t.Run(fmt.Sprintf("full=%t", full), func(t *testing.T) {
					result := extractLexicalFlow(t, source, full)
					got := goReadValueSourcesAt(result, 9)
					if hasGoReadSourceLine(got, 6) != test.unchanged {
						t.Fatalf("field sources=%+v; unchanged argument proof=%t", got, test.unchanged)
					}
					if !test.unchanged {
						missing := false
						for _, diagnostic := range result.Quality.Diagnostics {
							missing = missing || diagnostic.Code == basetypes.GapValueDefinitionMissing && diagnostic.Line == 9
						}
						if !missing {
							t.Fatal("unsupported mutation lost the field-read gap")
						}
					}
				})
			}
		})
	}
}

// TestGoReturnSummaryRejectsNonlocalTargets prevents selectors and runtime values borrowing a local summary.
func TestGoReturnSummaryRejectsNonlocalTargets(t *testing.T) {
	for _, statement := range []string{
		`value := external.makeN(input)`,
		`var makeN func(string) Item; value := makeN(input)`,
		`makeN := func(input string) Item { return Item{} }; value := makeN(input)`,
	} {
		for _, full := range []bool{false, true} {
			source := fmt.Sprintf(`package sample
import "external"
type Item struct{ F string }
func sink(string) {}
func makeN(input string) Item { return Item{F:input} }
func run(
 input string,
) {
 %s
 sink(value.F)
}`, statement)
			result := extractLexicalFlow(t, source, full)
			if got := goReadValueSourcesAt(result, 10); hasGoReadSourceLine(got, 7) {
				t.Fatalf("full=%t nonlocal target %q borrowed local return: %+v", full, statement, got)
			}
		}
	}
}

// TestGoRangeCandidateBindingsKeepSavedPointersIndependent covers candidate references escaping the loop binding.
func TestGoRangeCandidateBindingsKeepSavedPointersIndependent(t *testing.T) {
	const prefix = `package sample
type Item struct{ F string }
type Box struct{ P *Item }
func sink(string) {}
func run(first, second, third string) {
 a := &Item{F:first}
 b := &Item{F:second}
 values := []*Item{a,b}
`
	for _, test := range []struct {
		name, middle string
		want         []goReadValueSource
	}{
		{"read only", " for _, item := range values { sink(item.F) }\n", []goReadValueSource{{line: 6}}},
		{"single slot is index", " for index := range values { _ = index }\n", []goReadValueSource{{line: 6}}},
		{"no binding", " for range values { sink(first) }\n", []goReadValueSource{{line: 6}}},
		{"saved local", " p := a\n for _, item := range values { p = item; sink(p.F) }\n", []goReadValueSource{{line: 6}}},
		{"saved candidate after loop", " p := a\n for _, item := range values { p = item }\n sink(p.F)\n", []goReadValueSource{{line: 6}}},
		{"saved candidate after branch", " p := a\n if first != \"\" { p = b }\n sink(p.F)\n", []goReadValueSource{{line: 6}}},
		{"saved field", " box := Box{P:a}\n for _, item := range values { box.P = item; sink(box.P.F) }\n", []goReadValueSource{{line: 6}}},
		{"later independent write", " for _, item := range values { sink(item.F) }\n b.F = third\n", []goReadValueSource{{line: 6}}},
		{"strong overwrite", " for _, item := range values { sink(item.F) }\n a.F = third\n", []goReadValueSource{{line: 10}}},
		{"candidate weak write", " for _, item := range values { item.F = third }\n", []goReadValueSource{{line: 6, candidate: true}, {line: 9, candidate: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := prefix + test.middle + " sink(a.F)\n}"
			readLine := strings.Count(prefix+test.middle, "\n") + 1
			for _, full := range []bool{false, true} {
				result := extractLexicalFlow(t, source, full)
				if got := goReadValueSourcesAt(result, readLine); !reflect.DeepEqual(got, test.want) {
					t.Fatalf("full=%t saved a field=%+v, want %+v", full, got, test.want)
				}
				if strings.Contains(test.middle, " sink(p.F)\n") {
					want := []goReadValueSource{{line: 6, candidate: true}, {line: 7, candidate: true}}
					if got := goReadValueSourcesAt(result, readLine-1); !reflect.DeepEqual(got, want) {
						t.Fatalf("full=%t saved selection=%+v, want %+v", full, got, want)
					}
				}
			}
		})
	}
}
