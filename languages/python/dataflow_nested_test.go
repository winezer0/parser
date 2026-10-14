package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonNestedFunctionArgumentBelongsOnlyToInner checks callable flow ownership.
func TestPythonNestedFunctionArgumentBelongsOnlyToInner(t *testing.T) {
	const source = "def sink(value):\n    return value\n\ndef outer():\n    def inner():\n        sink(1)\n    return inner()\n"
	options := []struct {
		name  string
		value pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options = append(options, struct {
		name  string
		value pipeline.ExtractOptions
	}{"full_only", fullOnly})
	for _, mode := range options {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(mode.value).Extract("nested.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			inner := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "inner" {
					inner = node.ID
				}
			}
			if inner == "" {
				t.Fatal("missing inner function")
			}
			count := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 6 {
					continue
				}
				count++
				target := basetypes.ToNodeFromID(edge.To)
				if edge.Meta[basetypes.MetaCallerCallable] != inner || edge.SourceCol != 9 || edge.Meta[basetypes.MetaArgIndex] != 1 || target.Name != "sink" {
					t.Errorf("nested argument=%#v target=%#v", edge, target)
				}
			}
			if count != 1 {
				t.Errorf("nested arg_of count=%d, want 1", count)
			}
		})
	}
}
