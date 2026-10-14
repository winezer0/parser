package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoFullOnlyCompositeReturnUsesValues checks keyed initializer sources.
func TestGoFullOnlyCompositeReturnUsesValues(t *testing.T) {
	const source = `package sample
type Pair struct { Left int; Right int }
func pair(left, right int) Pair { return Pair{Left: left, Right: right} }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewGoExtractorWithOptions(options).Extract("pair.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, params := "", map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "pair" {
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
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner && edge.Line == 3 {
			seen[edge.From] = true
		}
	}
	if !seen[params["left"]] || !seen[params["right"]] || len(seen) != 2 {
		t.Fatalf("composite return sources=%v, want only left and right parameters", seen)
	}
}
