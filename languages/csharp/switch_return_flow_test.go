package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpFullOnlySwitchReturnUsesArmValues checks source selection.
func TestCSharpFullOnlySwitchReturnUsesArmValues(t *testing.T) {
	src := []byte(`class Chooser { int Choose(int selector, int left, int right) { return selector switch { 0 => left, _ => right }; } }`)
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCSharpExtractorWithOptions(opts).Extract("switch.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := ""
	params := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Choose" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam {
			params[node.Name] = node.ID
		}
	}
	if owner == "" || params["selector"] == "" || params["left"] == "" || params["right"] == "" {
		t.Fatalf("owner=%q params=%v", owner, params)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
			seen[edge.From] = true
		}
	}
	if !seen[params["left"]] || !seen[params["right"]] || seen[params["selector"]] || len(seen) != 2 {
		t.Fatalf("switch return sources=%v params=%v", seen, params)
	}
}
