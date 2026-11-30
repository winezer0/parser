package golang

import (
	"fmt"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoDeclaredZeroFields requires lexical evidence and preserves unknown storage.
func TestGoDeclaredZeroFields(t *testing.T) {
	for _, test := range []struct {
		name, source string
		zeroFields   string
		missing      bool
	}{
		{"struct", `type T struct{ F string }; func run(){ var x T; sink(x.F) }`, "F", false},
		{"forward_type", `func run(){ var x T; sink(x.F) }; type T struct{ F string }`, "F", false},
		{"blank_field", `type T struct{ _ string; F string }; func run(){ var x T; sink(x.F) }`, "F", false},
		{"anonymous", `func run(){ var x struct{ F, G string }; sink(x.F, x.G) }`, "F,G", false},
		{"nested", `type T struct{ N struct{ F string } }; func run(){ var x T; sink(x.N.F) }`, "N", true},
		{"local_shadow", `type T struct{ F string }; func run(){ type T struct{ G string }; var x T; sink(x.G) }`, "G", false},
		{"nonstruct_shadow", `type T struct{ F string }; func run(){ type T string; var x T; sink(x.F) }`, "", true},
		{"pointer", `type T struct{ F string }; func run(){ var x *T; sink(x.F) }`, "", true},
		{"imported", `import "other"; func run(){ var x other.T; sink(x.F) }`, "", true},
		{"other_file", `func run(){ var x T; sink(x.F) }`, "", true},
		{"alias", `type T = struct{ F string }; func run(){ var x T; sink(x.F) }`, "", true},
		{"type_parameter", `type T struct{ F string }; func run[T any](){ var x T; sink(x.F) }`, "", true},
		{"receiver_parameter", `type T struct{ F string }; type Box[U any] struct{}; func (Box[T]) Run(){ var x T; _ = x }`, "", false},
		{"grouped_type_order", `type B struct{ Outer string }; func run(){ type (A struct{ N B }; B struct{ Inner string }); var x A; sink(x.N.Outer) }`, "N", true},
		{"nested_replacement", `type N struct{ F string }; type T struct{ N N }; func run(input string){ var x T; x.N = N{F:input}; sink(x.N.F) }`, "N", true},
		{"nested_unknown", `type N struct{ F string }; type T struct{ N N }; func run(){ var x T; x.N = unknown(); sink(x.N.F) }`, "N", true},
		{"unknown_assignment", `type T struct{ F string }; func run(){ var x T; x = unknown(); sink(x.F) }`, "F", true},
		{"unknown_return", `type T struct{ F string }; func unknown() T { return T{} }; func run(){ x := unknown(); sink(x.F) }`, "", true},
		{"unknown_range", `type T struct{ F string }; func run(xs []T){ for _, x := range xs { sink(x.F) } }`, "", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, full := range []bool{false, true} {
				result := extractZeroTest(t, "package sample\n"+test.source, full)
				fields := map[string]bool{}
				for _, node := range result.Nodes {
					if node.Name == goZeroValueName {
						fields[node.Meta[basetypes.MetaFieldPath].(string)] = true
						if node.Meta[basetypes.MetaValueZeroInitialized] != true || node.StartLine != 2 || node.StartCol == 0 {
							t.Fatalf("zero definition lacks declaration evidence: %+v", node)
						}
					}
				}
				want := map[string]bool{}
				if test.zeroFields != "" {
					for _, field := range strings.Split(test.zeroFields, ",") {
						want[field] = true
					}
				}
				if len(fields) != len(want) {
					t.Fatalf("full=%t zero fields=%v, want %v", full, fields, want)
				}
				for field := range want {
					if !fields[field] {
						t.Fatalf("full=%t missing zero field %s", full, field)
					}
				}
				missing := false
				for _, diagnostic := range result.Quality.Diagnostics {
					missing = missing || diagnostic.Code == basetypes.GapValueDefinitionMissing
				}
				if missing != test.missing {
					t.Fatalf("full=%t missing=%t, want %t: %+v", full, missing, test.missing, result.Quality)
				}
			}
		})
	}
}

// TestGoDeclaredZeroBudget keeps bounded initialization loss visible rather than reporting complete facts.
func TestGoDeclaredZeroBudget(t *testing.T) {
	var source strings.Builder
	source.WriteString("package sample\ntype T struct{\n")
	for i := 0; i < 70; i++ {
		fmt.Fprintf(&source, "F%d string\n", i)
	}
	source.WriteString("}\nfunc run(){ var x T; sink(x.F69) }")
	result := extractZeroTest(t, source.String(), false)
	if !result.Quality.Truncated || result.Quality.OverallStatus != basetypes.StageStatusPartial {
		t.Fatalf("bounded initialization reported complete facts: %+v", result.Quality)
	}
	for _, diagnostic := range result.Quality.Diagnostics {
		if diagnostic.Code == basetypes.GapValueBindingBudget {
			return
		}
	}
	t.Fatal("missing value binding budget diagnostic")
}

// extractZeroTest exercises both independent flow modes without enabling both emitters together.
func extractZeroTest(t *testing.T, source string, full bool) *basetypes.ExtractionResult {
	t.Helper()
	extractor := NewGoExtractor()
	if full {
		options := pipeline.FullValueFlowOptions()
		options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
		extractor = NewGoExtractorWithOptions(options)
	}
	result, err := extractor.Extract("zero.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// TestGoDeclaredZeroUpdates distinguishes strong kills, branch alternatives and external mutations.
func TestGoDeclaredZeroUpdates(t *testing.T) {
	for _, test := range []struct {
		name, statements string
		zeroReaches      bool
		opaque           bool
	}{
		{"strong", "x.F = input", false, false},
		{"conditional", "if flag { x.F = input }", true, false},
		{"opaque", "mutate(&x, input)", true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			const prefix = "package sample\ntype T struct{ F string }\nfunc mutate(x *T, s string) {}\nfunc run(input string, flag bool){\n var x T\n "
			result := extractZeroTest(t, prefix+test.statements+"\n sink(x.F)\n}", true)
			zeroIDs := map[string]bool{}
			for _, node := range result.Nodes {
				if node.Name == goZeroValueName {
					zeroIDs[node.ID] = true
					if node.StartLine != 5 {
						t.Fatalf("zero definition moved after declaration: %+v", node)
					}
				}
			}
			zeroReaches, opaque := false, false
			reads := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || edge.Line != 7 || edge.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessRead {
					continue
				}
				reads++
				zeroReaches = zeroReaches || zeroIDs[edge.From]
				if test.name == "conditional" && edge.Meta[basetypes.MetaCandidate] != true {
					t.Fatalf("conditional alternative became verified: %+v", edge)
				}
				if edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionOpaqueOutput {
					opaque = true
					if edge.Meta[basetypes.MetaCandidate] != true {
						t.Fatalf("external mutation became verified: %+v", edge)
					}
				}
			}
			if reads == 0 || zeroReaches != test.zeroReaches || opaque != test.opaque {
				t.Fatalf("zero reaches=%t opaque=%t, want %t/%t", zeroReaches, opaque, test.zeroReaches, test.opaque)
			}
			if test.opaque {
				found := false
				for _, diagnostic := range result.Quality.Diagnostics {
					found = found || diagnostic.Code == basetypes.GapOpaqueValueFlow
				}
				if !found {
					t.Fatal("external mutation diagnostic was lost")
				}
			}
		})
	}
}
