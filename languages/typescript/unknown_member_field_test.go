package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSUnknownMemberKeepsUnresolvedReadWrite checks field facts without receiver proof.
func TestTSUnknownMemberKeepsUnresolvedReadWrite(t *testing.T) {
	src := []byte(`class Box { x = 1; }
function inspect(obj: any) {
  const value = obj.x;
  obj.x = value;
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("unknown-member.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[basetypes.EdgeKind]bool{}
			for _, edge := range result.Edges {
				if edge.Line != 3 && edge.Line != 4 {
					continue
				}
				if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if !basetypes.IsUnresolvedTarget(edge.To) || target.NodeKind != basetypes.KindField || target.Name != "x" {
					t.Fatalf("unknown receiver claimed Box.x: %#v", edge)
				}
				seen[edge.Kind] = true
			}
			if !seen[basetypes.EdgeReads] || !seen[basetypes.EdgeWrites] {
				t.Fatalf("missing unresolved field facts: %v", seen)
			}
		})
	}
}
