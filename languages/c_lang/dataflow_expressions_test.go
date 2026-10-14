package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCFullFlowExpressionBranches checks complex sources without changing base-flow ownership.
func TestCFullFlowExpressionBranches(t *testing.T) {
	source := []byte(`int callee(int value) { return value; }
void run(int a, int b) {
    int conditional = a ? a : b;
    int grouped = (a);
    int binary = a + b;
    int casted = (int)b;
    int values[2] = {a, b};
    int called = callee(a + b);
    int literal = 'z';
}
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("expressions.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			ids := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindLocal || node.Kind == basetypes.KindParam {
					ids[node.Name] = node.ID
				}
			}
			for _, name := range []string{"a", "b", "conditional", "grouped", "binary", "casted", "values", "called", "literal"} {
				if ids[name] == "" {
					t.Fatalf("missing %s node", name)
				}
			}
			flows := map[string]bool{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow {
					flows[edge.From+"->"+edge.To] = true
				}
			}
			for _, pair := range [][2]string{{"a", "conditional"}, {"b", "conditional"}, {"a", "binary"}, {"b", "binary"}, {"b", "casted"}, {"a", "values"}, {"b", "values"}} {
				got := flows[ids[pair[0]]+"->"+ids[pair[1]]]
				if want := mode.name == "full"; got != want {
					t.Errorf("flow %s -> %s = %v, want %v", pair[0], pair[1], got, want)
				}
			}
			if !flows[ids["a"]+"->"+ids["grouped"]] {
				t.Error("parenthesized direct value must flow in both modes")
			}
		})
	}
}

// TestCFullFlowComplexArgumentsAndReturn checks complex expressions at call and return boundaries.
func TestCFullFlowComplexArgumentsAndReturn(t *testing.T) {
	source := []byte(`void sink(int x, int y);
int run(int a, int b) {
    sink(a + b, (int)b);
    return a ? a : b;
}
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("boundaries.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			ids := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindParam || node.Kind == basetypes.KindFunction {
					ids[node.Name] = node.ID
				}
			}
			if ids["a"] == "" || ids["b"] == "" || ids["run"] == "" {
				t.Fatalf("missing boundary nodes: %v", ids)
			}
			found := map[string]bool{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.To == ids["run"] {
					found[edge.From] = true
				}
			}
			for _, name := range []string{"a", "b"} {
				if got, want := found[ids[name]], mode.name == "full"; got != want {
					t.Errorf("%s -> return = %v, want %v", name, got, want)
				}
			}
		})
	}
}
