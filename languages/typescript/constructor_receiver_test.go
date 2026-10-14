package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSConstructorInitializerProvidesCallReceiver checks local constructor evidence.
func TestTSConstructorInitializerProvidesCallReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
	function use() {
  let item = new Alpha();
  item.run();
	}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"structure", pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}}, {"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full-only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("constructor-receiver.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 4 && basetypes.ToNodeFromID(edge.To).Method == "run" {
					if edge.Meta[basetypes.MetaReceiverType] != "Alpha" {
						t.Fatalf("constructor receiver type=%v", edge.Meta[basetypes.MetaReceiverType])
					}
					return
				}
			}
			t.Fatal("missing constructor receiver call")
		})
	}
}

// TestTSShadowedConstructorDoesNotClaimClassReceiver checks constructor binding identity.
func TestTSShadowedConstructorDoesNotClaimClassReceiver(t *testing.T) {
	src := []byte(`class Box { run(): void {} }
function use(Box: new () => any) {
  let item = new Box();
  item.run();
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("shadow-constructor.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Line != 4 || basetypes.ToNodeFromID(edge.To).Method != "run" {
					continue
				}
				if edge.Meta[basetypes.MetaReceiverType] == "Box" {
					t.Fatalf("parameter constructor borrowed class receiver: %#v", edge)
				}
				return
			}
			t.Fatal("missing item.run call")
		})
	}
}
