package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonComprehensionArgumentUsesValueBody checks data and control evidence.
func TestPythonComprehensionArgumentUsesValueBody(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef predicate(item):\n    return True\ndef run(outer, items):\n    sink([outer for item in items if predicate(item)])\n"
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(options).Extract("comprehension.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 6 || edge.SourceCol != 5 {
			continue
		}
		seen[basetypes.ToNodeFromID(edge.From).Name]++
	}
	if len(seen) != 1 || seen["outer"] != 1 {
		t.Errorf("result sources=%v, want only outer", seen)
	}
}

// TestPythonComprehensionBindingShadowsOuterParameter avoids false value flow.
func TestPythonComprehensionBindingShadowsOuterParameter(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef run(item, items):\n    sink([item for item in items])\n"
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(options).Extract("comprehension_shadow.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 4 && edge.SourceCol == 5 && basetypes.ToNodeFromID(edge.From).Name == "item" {
			t.Errorf("comprehension item borrowed outer parameter: %#v", edge)
		}
	}
}
