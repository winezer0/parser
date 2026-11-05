package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonFullOnlyAssignmentsChecksFlows checks compound local and field assignments.
func TestPythonFullOnlyAssignmentsChecksFlows(t *testing.T) {
	const source = "def run(x, obj):\n    y = x + 1\n    obj.field = y\n    return y\n"
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(opts).Extract("assignments.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"x>y": false, "y>$access_value": false, "y>run": false}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		from := basetypes.ToNodeFromID(edge.From).Name
		to := basetypes.ToNodeFromID(edge.To).Name
		key := from + ">" + to
		if to == "$access_value" && (edge.Meta[basetypes.MetaFieldPath] != "field" || edge.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessWrite) {
			t.Fatalf("invalid field write binding: %#v", edge.Meta)
		}
		if _, ok := want[key]; ok {
			want[key] = true
		}
	}
	for flow, seen := range want {
		if !seen {
			t.Errorf("missing value flow %s", flow)
		}
	}
}

// TestPythonBaseParenthesizedArgumentChecksFlow checks a simple grouped source.
func TestPythonBaseParenthesizedArgumentChecksFlow(t *testing.T) {
	const source = "def run(x):\n    sink((x))\n"
	result, err := NewPythonExtractor().Extract("grouped.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.From).Name == "x" && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("grouped parameter argument edges=%d, want 1", count)
	}
}
