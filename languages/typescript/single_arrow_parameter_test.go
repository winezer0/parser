package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSSingleArrowParameterKeepsSignatureAndFlow checks unparenthesized arrows.
func TestTSSingleArrowParameterKeepsSignatureAndFlow(t *testing.T) {
	src := []byte(`const identity = item => sink(item);
function use(value: string) { return identity(value); }`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	modes := []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full-only", fullOnly},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			assertTSSingleArrowParameter(t, src, mode.options)
		})
	}
}

// assertTSSingleArrowParameter checks one flow configuration.
func assertTSSingleArrowParameter(t *testing.T, src []byte, options pipeline.ExtractOptions) {
	t.Helper()
	result, err := NewTypeScriptExtractorWithOptions(options).Extract("single-arrow.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var functionID, paramID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "identity" {
			functionID = node.ID
			if node.ArgCount == nil || !node.ArgCount.Contains(1) || node.ArgCount.Contains(0) {
				t.Fatalf("identity arity=%#v", node.ArgCount)
			}
		}
		if node.Kind == basetypes.KindParam && node.Name == "item" {
			paramID = node.ID
			if node.Meta[basetypes.MetaPosition] != 1 {
				t.Fatalf("item position=%v", node.Meta[basetypes.MetaPosition])
			}
		}
	}
	if functionID == "" || paramID == "" {
		t.Fatalf("missing arrow function or parameter: function=%q parameter=%q", functionID, paramID)
	}
	paramOf, argOf := false, false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeParamOf && edge.From == paramID && edge.To == functionID {
			paramOf = true
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == paramID && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			argOf = true
		}
	}
	if !paramOf || !argOf {
		t.Fatalf("bare arrow edges: param_of=%v arg_of=%v", paramOf, argOf)
	}
}
