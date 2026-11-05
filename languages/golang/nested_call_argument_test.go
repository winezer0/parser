package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoFullOnlyNestedCallArgumentKeepsBothSources checks call expression provenance.
func TestGoFullOnlyNestedCallArgumentKeepsBothSources(t *testing.T) {
	src := []byte(`package sample
func source() int { return 1 }
func sink(value int) {}
func run(input int) { sink(source() + input) }
`)
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewGoExtractorWithOptions(opts).Extract("nested.go", src, nil)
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
	results := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.From == sourceID {
			results[edge.To] = true
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 4 && edge.Meta[basetypes.MetaArgIndex] == 1 {
			seen[edge.From] = true
			if results[edge.From] {
				seen[sourceID] = true
			}
		}
	}
	if !seen[inputID] || !seen[sourceID] {
		t.Fatalf("nested call argument sources=%v", seen)
	}
}
