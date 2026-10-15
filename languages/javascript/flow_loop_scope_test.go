package javascript

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestJSLoopNestedBlockRestoresFlowBinding(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "vulndemo", "others", "nested-loop-flow", "NestedLoop.js"))
	if err != nil {
		t.Fatal(err)
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options := []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
		{name: "full_only", opts: fullOnly},
	}
	for _, tc := range options {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(tc.opts).Extract("NestedLoop.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var outerValue, innerValue, outerRow string
			for _, node := range result.Nodes {
				if node == nil {
					continue
				}
				if node.Kind == basetypes.KindLocal && node.Name == "value" {
					switch node.StartLine {
					case 2:
						outerValue = node.ID
					case 6:
						innerValue = node.ID
					}
				}
				if node.Kind == basetypes.KindParam && node.Name == "row" {
					outerRow = node.ID
				}
			}
			if outerValue == "" || innerValue == "" || outerRow == "" {
				t.Fatalf("missing scoped nodes: outer=%q inner=%q row=%q", outerValue, innerValue, outerRow)
			}
			got := map[int]string{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeArgOf || basetypes.ToNodeFromID(edge.To).Name != "sink" {
					continue
				}
				got[edge.Line] = edge.From
			}
			if got[7] != innerValue || got[11] != outerValue || got[12] != outerRow {
				t.Fatalf("sink argument sources = %#v, want line 7=%q, line 11=%q and line 12=%q", got, innerValue, outerValue, outerRow)
			}
		})
	}
}
