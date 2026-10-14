package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoFullOnlyRangeSources preserves container-to-binding flow without a BaseValueFlow pass.
func TestGoFullOnlyRangeSources(t *testing.T) {
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewGoExtractorWithOptions(opts).Extract("range.go", []byte(`package demo
func use(values []string) {
 for _, item := range values { consume(item) }
 for range values {}
}
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	param, local := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "values" {
			param = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == "item" {
			local = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == "_" {
			t.Fatal("blank range slot became local")
		}
	}
	if param == "" || local == "" {
		t.Fatal("missing range endpoints")
	}
	found := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == param && edge.To == local {
			found = true
			if edge.Line != 3 {
				t.Fatalf("range edge line=%d", edge.Line)
			}
		}
	}
	if !found {
		t.Fatal("missing container-to-range-binding flow")
	}
}
