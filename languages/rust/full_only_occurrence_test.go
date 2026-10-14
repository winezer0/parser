package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustFullOnlySimpleArgument checks full flow without base facts.
func TestRustFullOnlySimpleArgument(t *testing.T) {
	const source = `fn sink(value: i32) {}
fn run(input: i32) { sink(input); }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("full-only.rs", []byte(source), nil)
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

// TestRustSameLineCallsKeepComplexSources checks call site identity.
func TestRustSameLineCallsKeepComplexSources(t *testing.T) {
	const source = `fn sink(value: i32) {}
fn run(a: i32, b: i32) { sink(a); sink(a + b); }
`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("same-line.rs", []byte(source), nil)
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
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 {
			counts[edge.From]++
		}
	}
	if counts[params["a"]] != 2 || counts[params["b"]] != 1 || len(counts) != 2 {
		t.Fatalf("same-line Rust argument sources=%v, want a twice and b once", counts)
	}
}
