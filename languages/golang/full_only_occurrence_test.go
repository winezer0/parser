package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoFullOnlySimpleArgument checks full flow without the base stage.
func TestGoFullOnlySimpleArgument(t *testing.T) {
	const source = `package sample
func sink(value int) {}
func run(input int) { sink(input) }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewGoExtractorWithOptions(options).Extract("full-only.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
		}
	}
	if inputID == "" {
		t.Fatal("missing input parameter")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.From == inputID && edge.Meta[basetypes.MetaArgIndex] == 1 {
			return
		}
	}
	t.Fatal("missing full-only input arg_of")
}

// TestGoSameLineCallsKeepComplexSources checks separate call occurrences.
func TestGoSameLineCallsKeepComplexSources(t *testing.T) {
	const source = `package sample
func sink(value int) {}
func run(a, b int) { sink(a); sink(a + b) }
`
	result, err := NewGoExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("same-line.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	params := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && (node.Name == "a" || node.Name == "b") {
			params[node.Name] = node.ID
		}
	}
	if params["a"] == "" || params["b"] == "" {
		t.Fatalf("missing parameters: %v", params)
	}
	counts := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 3 {
			counts[edge.From]++
		}
	}
	if counts[params["a"]] != 2 || counts[params["b"]] != 1 || len(counts) != 2 {
		t.Fatalf("same-line Go argument sources=%v, want a twice and b once", counts)
	}
}
