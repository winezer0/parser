package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpFullOnlyArrayReturnKeepsElementSources checks array initializer flow.
func TestCSharpFullOnlyArrayReturnKeepsElementSources(t *testing.T) {
	const source = `class Arrays {
    int[] Make(int left, int right) { return new[] { left, right }; }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCSharpExtractorWithOptions(options).Extract("Arrays.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, params := "", map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Make" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam && (node.Name == "left" || node.Name == "right") {
			params[node.Name] = node.ID
		}
	}
	if owner == "" || params["left"] == "" || params["right"] == "" {
		t.Fatalf("missing owner=%q params=%v", owner, params)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
			seen[edge.From] = true
		}
	}
	if !seen[params["left"]] || !seen[params["right"]] || len(seen) != 2 {
		t.Fatalf("array return sources=%v", seen)
	}
}
