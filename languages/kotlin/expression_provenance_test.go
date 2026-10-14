package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinFullExpressionProvenance checks both operands of common expressions.
func TestKotlinFullExpressionProvenance(t *testing.T) {
	cases := []struct{ name, expr string }{
		{"add", "a + b"},
		{"multiply", "a * b"},
		{"range", "a..b"},
		{"compare", "a < b"},
		{"equal", "a == b"},
		{"and", "a > 0 && b > 0"},
		{"or", "a > 0 || b > 0"},
		{"elvis", "a ?: b"},
		{"if", "if (flag) a else b"},
		{"when", "when (flag) { true -> a; else -> b }"},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range cases {
		for _, mode := range []struct {
			name string
			opts pipeline.ExtractOptions
		}{{"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
			t.Run(tc.name+"/"+mode.name, func(t *testing.T) {
				source := "fun flow(a: Int, b: Int, flag: Boolean) { val result = " + tc.expr + " }"
				result, err := NewKotlinExtractorWithOptions(mode.opts).Extract("flow.kt", []byte(source), nil)
				if err != nil {
					t.Fatal(err)
				}
				ids := map[string]string{}
				for _, node := range result.Nodes {
					if node != nil && (node.Kind == basetypes.KindParam || node.Kind == basetypes.KindLocal) {
						ids[node.Name] = node.ID
					}
				}
				seen := map[string]bool{}
				for _, edge := range result.Edges {
					if edge != nil && edge.Kind == basetypes.EdgeValueFlow && edge.To == ids["result"] {
						seen[edge.From] = true
					}
				}
				if ids["a"] == "" || ids["b"] == "" || ids["result"] == "" || !seen[ids["a"]] || !seen[ids["b"]] {
					t.Fatalf("provenance for %q: nodes=%#v sources=%#v", tc.expr, ids, seen)
				}
			})
		}
	}
}
