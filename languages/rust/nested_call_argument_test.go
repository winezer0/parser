package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustFullOnlyNestedCallArgumentKeepsBothSources checks call provenance.
func TestRustFullOnlyNestedCallArgumentKeepsBothSources(t *testing.T) {
	src := []byte(`fn source() -> i32 { 1 }
fn sink(value: i32) {}
fn run(input: i32) { sink(source() + input); }
`)
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(opts).Extract("nested.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID, sourceID := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
		}
		if node.Kind == basetypes.KindFunction && node.Name == "source" {
			sourceID = node.ID
		}
	}
	if inputID == "" || sourceID == "" {
		t.Fatalf("input=%q source=%q", inputID, sourceID)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 3 && edge.Meta[basetypes.MetaArgIndex] == 1 {
			seen[edge.From] = true
		}
	}
	if !seen[inputID] || !seen[sourceID] {
		t.Fatalf("nested call argument sources=%v", seen)
	}
}
