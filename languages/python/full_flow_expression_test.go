package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonFullOnlyConditionalArgumentSources checks bounded complex sources.
func TestPythonFullOnlyConditionalArgumentSources(t *testing.T) {
	const source = "def sink(value):\n    return value\ndef run(x, flag):\n    sink((x + 1) if flag else 2)\n"
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(options).Extract("conditional.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	runID := ""
	paramID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			runID = node.ID
		}
		if node.Kind == basetypes.KindParam && node.Name == "x" {
			paramID = node.ID
		}
	}
	if runID == "" || paramID == "" {
		t.Fatalf("run/x IDs=%q/%q", runID, paramID)
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 4 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "sink" || edge.SourceCol != 5 || edge.Meta[basetypes.MetaArgIndex] != 1 || edge.Meta[basetypes.MetaCallerCallable] != runID {
			t.Errorf("conditional argument=%#v target=%#v", edge, target)
		}
		if edge.From == paramID {
			seen["x"]++
		} else {
			seen[basetypes.ToNodeFromID(edge.From).Name]++
		}
	}
	for _, name := range []string{"x", "1", "2"} {
		if seen[name] != 1 {
			t.Errorf("source %s count=%d, all=%v", name, seen[name], seen)
		}
	}
	if len(seen) != 3 {
		t.Errorf("unexpected sources=%v", seen)
	}
}
