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
			if target.NodeKind != tc.kind || (target.Name != tc.name && target.Method != tc.name) || !basetypes.IsCanonicalUnresolvedTarget(target.ToNodeID()) {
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
			calls := map[int]string{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.From == owner {
					calls[edge.Line] = edge.To
				}
			}
			for _, line := range []int{2, 3, 4} {
				if !basetypes.IsCanonicalUnresolvedTarget(calls[line]) {
					t.Fatalf("line %d call target=%q", line, calls[line])
				}
				arguments, returns := 0, 0
				for _, edge := range result.Edges {
					if edge.Line != line {
						continue
					}
					if edge.Kind == basetypes.EdgeArgOf {
						arguments++
						if edge.To != calls[line] {
							t.Errorf("line %d argument target=%s want %s", line, edge.To, calls[line])
						}
					}
					if edge.Kind == basetypes.EdgeReturnsTo {
						returns++
						if edge.From != calls[line] {
							t.Errorf("line %d return source=%s want %s", line, edge.From, calls[line])
						}
					}
				}
				if arguments != 1 || returns != 1 {
					t.Errorf("line %d arguments=%d returns=%d", line, arguments, returns)
				}
			}
		})
	}
}
