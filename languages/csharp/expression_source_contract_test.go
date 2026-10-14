package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpExpressionReturnSources checks actual value operands instead of type or condition syntax.
func TestCSharpExpressionReturnSources(t *testing.T) {
	for _, expr := range []string{"(object)input", "input as object", "input is object", "(input)", "await input", "input[0]", "input ?? null", "$\"{input}\""} {
		t.Run(expr, func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewCSharpExtractorWithOptions(options).Extract("source.cs", []byte("class Service { object Run(dynamic input) { return "+expr+"; } }"), nil)
			if err != nil {
				t.Fatal(err)
			}
			var owner, input string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "Run" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindParam && node.Name == "input" {
					input = node.ID
				}
			}
			if owner == "" || input == "" {
				t.Fatal("missing owner or input")
			}
			found := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.From == input && edge.To == owner {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing input value flow for %s", expr)
			}
		})
	}
}
