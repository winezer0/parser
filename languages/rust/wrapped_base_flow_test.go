package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustWrappedBaseSourcesEmitOnce verifies parenthesized values preserve one fact per occurrence.
func TestRustWrappedBaseSourcesEmitOnce(t *testing.T) {
	const source = `fn sink(value: i32) {}
fn run(input: i32) { let output = (input); sink((output)); }
`
	result, err := NewRustExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("wrapped.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID, outputID := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == "output" {
			outputID = node.ID
		}
	}
	if inputID == "" || outputID == "" {
		t.Fatalf("input=%q output=%q", inputID, outputID)
	}
	flowCount, argCount := 0, 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == inputID && edge.To == outputID {
			flowCount++
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == outputID && edge.Line == 2 && edge.Meta[basetypes.MetaArgIndex] == 1 {
			argCount++
		}
	}
	if flowCount != 1 || argCount != 1 {
		t.Fatalf("flow=%d arg_of=%d, want 1 each", flowCount, argCount)
	}
}
