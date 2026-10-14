package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppFullOnlyAggregateReturnUsesValues checks aggregate initializer flow.
func TestCppFullOnlyAggregateReturnUsesValues(t *testing.T) {
	const source = `struct Pair { int left; int right; };
Pair makePair(int left, int right) { return Pair{left, right}; }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCppExtractorWithOptions(options).Extract("pair.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, params := "", map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "makePair" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam && (node.Name == "left" || node.Name == "right") {
			params[node.Name] = node.ID
		}
	}
	if owner == "" || params["left"] == "" || params["right"] == "" {
		t.Fatalf("missing owner=%q params=%v", owner, params)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner && edge.Line == 2 {
			seen[edge.From] = true
		}
	}
	if !seen[params["left"]] || !seen[params["right"]] || len(seen) != 2 {
		t.Fatalf("aggregate return sources=%v", seen)
	}
}
