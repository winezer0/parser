package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustUnknownFieldAccessStaysUnresolved verifies absent field declarations are not fabricated.
func TestRustUnknownFieldAccessStaysUnresolved(t *testing.T) {
	const source = `fn sink(value: i32) {}
fn run(mut item: Unknown, input: i32) { sink(item.value); item.value += input; }
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, test := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(test.opts).Extract("unknown_field.rs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			ownerID := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					ownerID = node.ID
				}
			}
			if ownerID == "" {
				t.Fatal("missing run function")
			}
			seen := map[basetypes.EdgeKind]bool{}
			for _, edge := range result.Edges {
				if edge.From != ownerID || edge.Line != 2 || (edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites) {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.IsResolved || target.Name != "value" || target.TypeName != "Unknown" {
					t.Fatalf("field edge target=%+v", target)
				}
				seen[edge.Kind] = true
			}
			if !seen[basetypes.EdgeReads] || !seen[basetypes.EdgeWrites] {
				t.Fatalf("field facts=%v", seen)
			}
		})
	}
}
