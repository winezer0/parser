package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustFullOnlyCompositeArgumentsKeepInput verifies composite expressions preserve parameter provenance.
func TestRustFullOnlyCompositeArgumentsKeepInput(t *testing.T) {
	const source = `fn sink<T>(value: T) {}
fn source() -> i32 { 1 }
struct Item { value: i32 }
fn run(input: i32) {
    sink((input));
    sink(-input);
    sink((input, 1));
    sink([input, 1]);
    sink(Item { value: input });
    sink(if input > 0 { input } else { source() });
    sink(match input { 0 => input, _ => source() });
}
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("composite_args.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
			break
		}
	}
	if inputID == "" {
		t.Fatal("missing input parameter")
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.From == inputID && edge.Meta[basetypes.MetaArgIndex] == 1 {
			seen[edge.Line] = true
		}
	}
	for _, line := range []int{5, 6, 7, 8, 9, 10, 11} {
		if !seen[line] {
			t.Fatalf("missing input argument flow at line %d: %v", line, seen)
		}
	}
}

// TestRustFullOnlyMatchBlockArgumentKeepsInput verifies block-bodied match arms preserve sources.
func TestRustFullOnlyMatchBlockArgumentKeepsInput(t *testing.T) {
	const source = `fn sink(value: i32) {}
fn run(flag: bool, input: i32) { sink(match flag { true => { input }, false => 0 }); }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("match_block.rs", []byte(source), nil)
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
		t.Fatal("missing input")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.From == inputID && edge.Line == 2 && edge.Meta[basetypes.MetaArgIndex] == 1 {
			return
		}
	}
	t.Fatal("missing match block input argument flow")
}
