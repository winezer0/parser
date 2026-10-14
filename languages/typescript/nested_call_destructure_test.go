package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSNestedCallDestructureKeepsReturnTargets checks nested call result bindings.
func TestTSNestedCallDestructureKeepsReturnTargets(t *testing.T) {
	src := []byte(`function source(): {data: {value: string}} { return {data: {value: 'ok'}}; }
function use() {
  const direct = source();
  const {data: {value: alias = 'fallback'}} = source();
  return alias;
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("nested-result.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			found := map[string]int{"direct": 0, "alias": 0}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReturnsTo || edge.Line < 3 || edge.Line > 4 {
					continue
				}
				name := basetypes.ToNodeFromID(edge.To).Name
				if _, ok := found[name]; ok {
					found[name]++
				}
			}
			for name, count := range found {
				if count != 1 {
					t.Errorf("source() result -> %s returns_to count = %d, want 1", name, count)
				}
			}
		})
	}
}
