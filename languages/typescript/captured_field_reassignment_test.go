package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSCapturedReceiverAfterBranchDoesNotClaimField checks closure evidence.
func TestTSCapturedReceiverAfterBranchDoesNotClaimField(t *testing.T) {
	src := []byte(`class Alpha { value = 1; run(): void {} }
class Beta { value = 2; run(): void {} }
function use(flag: boolean) {
  let item: Alpha = new Alpha();
  if (flag) { item = new Beta() as any; }
  const read = () => { item.run(); return item.value; };
  const shadow = (item: Alpha) => item.value;
  return read();
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("captured-field.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			shadowRead := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.Line == 6 && edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Fatalf("captured receiver claimed one class field: %#v", edge)
				}
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && edge.Meta[basetypes.MetaReceiver] == "item" {
					calls++
					if edge.Meta[basetypes.MetaReceiverMayVary] != true || edge.Meta[basetypes.MetaReceiverType] != nil {
						t.Fatalf("captured call claimed one class: %#v", edge)
					}
				}
				if edge.Kind == basetypes.EdgeReads && edge.Line == 7 && edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
					shadowRead = true
				}
			}
			if calls != 1 {
				t.Fatalf("captured receiver calls=%d, want one", calls)
			}
			if !shadowRead {
				t.Fatal("shadowing parameter lost its Alpha field")
			}
		})
	}
}
