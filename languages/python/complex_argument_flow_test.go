package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonFullOnlyComplexArgumentsKeepValueSources checks distinct expression forms.
func TestPythonFullOnlyComplexArgumentsKeepValueSources(t *testing.T) {
	cases := []struct {
		name, expr string
		want       map[string]int
	}{
		{"boolean", "True", map[string]int{"true": 1}},
		{"none", "None", map[string]int{"none": 1}},
		{"unary", "-2", map[string]int{"2": 1}},
		{"tuple", "(x, y)", map[string]int{"x": 1, "y": 1}},
		{"list", "[x, 2]", map[string]int{"x": 1, "2": 1}},
		{"dictionary", "{'key': x}", map[string]int{"x": 1}},
		{"conditional", "x if y else 2", map[string]int{"x": 1, "2": 1}},
		{"subscript", "x[0]", map[string]int{"$access_value": 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := "def sink(value):\n    return value\ndef run(x, y):\n    sink(" + tc.expr + ")\n"
			options := pipeline.FullValueFlowOptions()
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewPythonExtractorWithOptions(options).Extract("complex_args.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && edge.Line == 4 && edge.Meta[basetypes.MetaArgIndex] == 1 {
					seen[basetypes.ToNodeFromID(edge.From).Name]++
				}
			}
			if len(seen) != len(tc.want) {
				t.Errorf("sources=%v, want %v", seen, tc.want)
			}
			for name, count := range tc.want {
				if seen[name] != count {
					t.Errorf("source %s count=%d, want %d", name, seen[name], count)
				}
			}
		})
	}
}
