package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTypeScriptSameLineCallsKeepDistinctArguments verifies that both call sites retain source positions.
func TestTypeScriptSameLineCallsKeepDistinctArguments(t *testing.T) {
	src := []byte(`function sink(value: string) {}
function driver(input: string) {
  sink(input); sink(input);
}`)
	result, err := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("same-line.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	cols := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 3 && basetypes.ToNodeFromID(edge.From).Name == "input" && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			cols[edge.SourceCol] = true
		}
	}
	if !cols[3] || !cols[16] || len(cols) != 2 {
		t.Fatalf("same-line arg_of columns = %v, want 3 and 16", cols)
	}
}
