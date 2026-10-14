package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSReassignedClassFieldDoesNotClaimMethod checks mutable this-field types.
func TestTSReassignedClassFieldDoesNotClaimMethod(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
class Holder {
  service: Alpha = new Alpha();
  use(flag: boolean) {
    this.service.run();
    if (flag) { this.service = new Beta() as any; }
    this.service.run();
  }
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("class-field-reassigned.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			before, after := false, false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaReceiver] != "this.service" {
					continue
				}
				if edge.Line == 6 && edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
					before = true
				}
				if edge.Line == 8 {
					after = true
					if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
						t.Fatalf("reassigned field claimed one method receiver: %#v", edge)
					}
				}
			}
			if !before || !after {
				t.Fatalf("missing calls: before=%v after=%v", before, after)
			}
		})
	}
}
