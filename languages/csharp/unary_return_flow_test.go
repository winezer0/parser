package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpFullOnlyUnaryReturnPreservesParameter checks unary result provenance.
func TestCSharpFullOnlyUnaryReturnPreservesParameter(t *testing.T) {
	for _, tc := range []struct{ name, expression string }{
		{"negate", "-value"},
		{"complement", "~value"},
		{"parenthesized", "(-value)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("class MathBox { int Calculate(int value) { return " + tc.expression + "; } }")
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewCSharpExtractorWithOptions(opts).Extract("MathBox.cs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			methodID, paramID := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "Calculate" {
					methodID = node.ID
				}
				if node.Kind == basetypes.KindParam && node.Name == "value" {
					paramID = node.ID
				}
			}
			if methodID == "" || paramID == "" {
				t.Fatalf("method=%q param=%q", methodID, paramID)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.From == paramID && edge.To == methodID {
					return
				}
			}
			t.Fatalf("missing unary return flow for %s", tc.expression)
		})
	}
}
