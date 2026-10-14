package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSDestructuredMemberDoesNotInheritContainerType checks member type evidence.
func TestTSDestructuredMemberDoesNotInheritContainerType(t *testing.T) {
	src := []byte(`class Child { value = "child"; }
class Box { x: Child = new Child(); value = "box"; }
function driver(box: Box) {
  const {x}: Box = box;
  return x.value;
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", func() pipeline.ExtractOptions {
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return opts
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("destructure.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var boxValueID string
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindField && node.Name == "value" && node.Meta[basetypes.MetaReceiver] == "Box" {
					boxValueID = node.ID
				}
			}
			if boxValueID == "" {
				t.Fatal("missing Box.value contrast field")
			}
			unresolved := 0
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeReads || edge.Line != 5 {
					continue
				}
				if edge.To == boxValueID {
					t.Fatalf("destructured x.value borrowed Box.value: %#v", edge)
				}
				if target := basetypes.ToNodeFromID(edge.To); target.Name == "value" && !target.IsResolved && edge.Meta[basetypes.MetaReceiverType] == nil {
					unresolved++
				}
			}
			if unresolved != 1 {
				t.Fatalf("unresolved x.value reads=%d, want 1", unresolved)
			}
		})
	}
}
