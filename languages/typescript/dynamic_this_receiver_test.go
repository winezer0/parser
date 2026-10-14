package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSDynamicThisDoesNotUseOuterClassFieldType distinguishes functions from arrows.
func TestTSDynamicThisDoesNotUseOuterClassFieldType(t *testing.T) {
	src := []byte(`class Service { create(): void {} }
class Controller {
  service: Service;
  outer(): void {
    function nested(): void { this.service.create(); }
    const arrow = () => this.service.create();
    nested(); arrow();
  }
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("dynamic-this-call.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[int]string{5: "", 6: "Service"}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaReceiver] != "this.service" {
					continue
				}
				expected, ok := want[edge.Line]
				if !ok {
					continue
				}
				if edge.Meta[basetypes.MetaReceiverType] != expected && !(expected == "" && edge.Meta[basetypes.MetaReceiverType] == nil) {
					t.Fatalf("line %d receiver type = %v, want %q", edge.Line, edge.Meta[basetypes.MetaReceiverType], expected)
				}
				delete(want, edge.Line)
			}
			if len(want) != 0 {
				t.Fatalf("missing calls at lines %v", want)
			}
		})
	}
}
