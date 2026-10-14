package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTypeScriptFullOnlySimpleArgument keeps direct argument flow without Base.
func TestTypeScriptFullOnlySimpleArgument(t *testing.T) {
	src := []byte(`function sink(value: string) {}
function driver(input: string) {
  sink(input);
}
`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewTypeScriptExtractorWithOptions(options).Extract("flow.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 3 {
			continue
		}
		if basetypes.ToNodeFromID(edge.From).Name == "input" && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			return
		}
	}
	t.Fatal("missing input -> sink arg_of in Full-only mode")
}
