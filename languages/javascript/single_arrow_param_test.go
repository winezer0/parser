package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSSingleArrowParameterHasSignatureAndFlow checks unparenthesized arrows.
func TestJSSingleArrowParameterHasSignatureAndFlow(t *testing.T) {
	source := []byte("const run = value => sink(value);\n")
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions(), fullOnly} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("single_arrow.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		var owner, param string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindClosure {
				owner = node.ID
			}
			if node.Kind == basetypes.KindFunction && node.Name == "run" {
				if node.ArgCount == nil || !node.ArgCount.Contains(1) {
					t.Errorf("run arity = %#v, want one", node.ArgCount)
				}
			}
			if node.Kind == basetypes.KindParam && node.Name == "value" {
				param = node.ID
			}
		}
		if owner == "" || param == "" {
			t.Fatalf("missing run/parameter: %q %q", owner, param)
		}
		paramOf, argOf := 0, 0
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeParamOf && edge.From == param && edge.To == owner {
				paramOf++
			}
			if edge.Kind == basetypes.EdgeArgOf && edge.From == param && basetypes.ToNodeFromID(edge.To).Name == "sink" {
				argOf++
			}
		}
		if paramOf != 1 || argOf != 1 {
			t.Errorf("parameter/argument facts = %d/%d", paramOf, argOf)
		}
	}
}
