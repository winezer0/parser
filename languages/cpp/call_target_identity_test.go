package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppFlowCallTargetIsCanonical keeps unresolved callable identity structured before normalization.
func TestCppFlowCallTargetIsCanonical(t *testing.T) {
	for _, tc := range []struct {
		expr, name string
		kind       basetypes.NodeKind
	}{
		{"consume(input)", "consume", basetypes.KindFunction},
		{"box.consume(input)", "consume", basetypes.KindMethod},
		{"space::Box::consume(input)", "consume", basetypes.KindMethod},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			node, src := cppContractSyntax(t, "void use(){"+tc.expr+";}", "call_expression")
			target := cppCallTarget(node.ChildByFieldName("function"), src)
			_, idErr := basetypes.ParseNativeID(target.ToNodeID())
			if target.IsResolved || target.NodeKind != tc.kind || (target.Name != tc.name && target.Method != tc.name) || idErr != nil || target.ToNodeID() != target.NativeNodeID() {
				t.Fatalf("noncanonical target=%#v id=%s", target, target.ToNodeID())
			}
		})
	}
}

// TestCppUnknownCallFlowIdentity preserves structural targets across argument and result facts.
func TestCppUnknownCallFlowIdentity(t *testing.T) {
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{
		"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full_only": fullOnly,
	} {
		t.Run(mode, func(t *testing.T) {
			const source = `int run(Unknown box, int input) {
  int first = box.consume(input);
  int second = space::Box::consume(input);
  return box.consume(input);
}`
			result, err := NewCppExtractorWithOptions(options).Extract("unknown_calls.cpp", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner := findTestCppFuncID(result, "run")
			calls := map[int]*basetypes.Edge{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.From == owner {
					calls[edge.Line] = edge
				}
			}
			for _, line := range []int{2, 3, 4} {
				call := calls[line]
				if call == nil || !call.HasUnresolvedTarget() {
					t.Fatalf("line %d missing unresolved call: %+v", line, call)
				}
				arguments, returns, candidates := 0, 0, 0
				for _, edge := range result.Edges {
					if edge.Line != line {
						continue
					}
					if edge.Kind == basetypes.EdgeArgOf {
						arguments++
						if edge.To != call.To {
							t.Errorf("line %d argument target=%s want %s", line, edge.To, call.To)
						}
					}
					if edge.Kind == basetypes.EdgeReturnsTo {
						if edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionOpaqueCall {
							candidates++
							if edge.From != owner || !basetypes.IsCandidateValueEdge(edge) ||
								edge.Meta[basetypes.MetaCalleeTarget] != call.To ||
								edge.Meta[basetypes.MetaOccurrenceID] != call.Meta[basetypes.MetaOccurrenceID] {
								t.Errorf("line %d opaque result loses call identity: %+v", line, edge)
							}
							continue
						}
						returns++
						if edge.From != call.To {
							t.Errorf("line %d return source=%s want %s", line, edge.From, call.To)
						}
					}
				}
				wantCandidates := 0
				if mode != "default" && line != 4 {
					wantCandidates = 1
				}
				if arguments != 1 || returns != 1 || candidates != wantCandidates {
					t.Errorf("line %d arguments=%d returns=%d candidates=%d, want 1, 1, %d", line, arguments, returns, candidates, wantCandidates)
				}
			}
		})
	}
}
