package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSConditionalReceiverFieldDoesNotClaimOneClass checks branch ambiguity.
func TestTSConditionalReceiverFieldDoesNotClaimOneClass(t *testing.T) {
	src := []byte(`class Alpha { value = 1; }
class Beta { value = 2; }
function use(flag: boolean) {
  let item: Alpha = new Alpha();
  const before = item.value;
  if (flag) { item = new Beta() as any; }
  return item.value;
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("conditional-field.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			beforeResolved := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.Line == 5 && edge.Meta[basetypes.MetaReceiverType] == "Alpha" {
					beforeResolved = true
				}
				if edge.Kind == basetypes.EdgeReads && edge.Line == 7 && edge.SourceCol > 0 && edge.Meta[basetypes.MetaReceiverType] != nil {
					t.Fatalf("conditional field claimed one receiver: %#v", edge)
				}
			}
			if !beforeResolved {
				t.Fatal("access before reassignment lost its Alpha field")
			}
		})
	}
}
