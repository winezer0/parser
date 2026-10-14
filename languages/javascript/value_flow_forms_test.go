package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSAugmentedAssignmentPreservesBothInputs checks compound update sources.
func TestJSAugmentedAssignmentPreservesBothInputs(t *testing.T) {
	source := []byte("function run(left, right) {\n  let sum = left;\n  sum += right;\n  sink(sum);\n}\n")
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions(), fullOnly} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("compound.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindParam || node.Kind == basetypes.KindLocal {
				ids[node.Name] = node.ID
			}
		}
		for _, name := range []string{"left", "right", "sum"} {
			if ids[name] == "" {
				t.Fatalf("missing %s node", name)
			}
		}
		seen := map[string]int{}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.Line == 3 && edge.To == ids["sum"] {
				if edge.From == ids["left"] {
					seen["left"]++
				}
				if edge.From == ids["right"] {
					seen["right"]++
				}
			}
			if edge.Kind == basetypes.EdgeArgOf && edge.Line == 4 && edge.From == ids["sum"] && basetypes.ToNodeFromID(edge.To).Name == "sink" {
				seen["sink"]++
			}
		}
		if seen["right"] != 1 || seen["sink"] != 1 {
			t.Errorf("compound update facts = %#v", seen)
		}
	}
}

// TestJSReturnMemberCallPreservesCallee checks the returned call identity.
func TestJSReturnMemberCallPreservesCallee(t *testing.T) {
	source := []byte("function run(input) {\n  return source(input).value;\n}\n")
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions(), fullOnly} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("return_member.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		var runID string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindFunction && node.Name == "run" {
				runID = node.ID
			}
		}
		if runID == "" {
			t.Fatal("missing run function")
		}
		seen := 0
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReturnsTo && edge.To == runID && edge.Line == 2 && basetypes.ToNodeFromID(edge.From).Name == "source" {
				seen++
			}
		}
		if seen != 1 {
			t.Errorf("return call facts = %d, want 1", seen)
		}
	}
}

// TestJSFullFlowCompositeArgumentsPreserveInputSources checks expression propagation.
func TestJSFullFlowCompositeArgumentsPreserveInputSources(t *testing.T) {
	source := []byte("function run(a, b) {\n" +
		"  sink([a, b]);\n" +
		"  sink({left: a, right: b});\n" +
		"  sink(`value:${a}`);\n" +
		"  sink(a + b);\n" +
		"  sink(a ? b : a);\n" +
		"  sink(!a);\n" +
		"  sink(...[a, b]);\n" +
		"}\n")
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaScriptExtractorWithOptions(options).Extract("composite_args.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	params := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam {
			params[node.Name] = node.ID
		}
	}
	if params["a"] == "" || params["b"] == "" {
		t.Fatalf("missing input params: %#v", params)
	}
	want := map[int]map[string]int{
		2: {"a": 1, "b": 1}, 3: {"a": 1, "b": 1}, 4: {"a": 1},
		5: {"a": 1, "b": 1}, 6: {"a": 1, "b": 1}, 7: {"a": 1}, 8: {"a": 1, "b": 1},
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || basetypes.ToNodeFromID(edge.To).Name != "sink" {
			continue
		}
		for name, id := range params {
			if edge.From == id {
				want[edge.Line][name]--
			}
		}
	}
	for line, sources := range want {
		for name, remaining := range sources {
			if remaining != 0 {
				t.Errorf("line %d source %s: remaining %d", line, name, remaining)
			}
		}
	}
}

// TestJSParenthesizedAssignmentUsesOneSource checks Base and Full handoff.
func TestJSParenthesizedAssignmentUsesOneSource(t *testing.T) {
	source := []byte("function run(input) {\n  const copy = (((input)));\n  sink(copy);\n}\n")
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("paren_assign.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindLocal || node.Kind == basetypes.KindParam {
				ids[node.Name] = node.ID
			}
		}
		flow, arg := 0, 0
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.From == ids["input"] && edge.To == ids["copy"] && edge.Line == 2 {
				flow++
			}
			if edge.Kind == basetypes.EdgeArgOf && edge.From == ids["copy"] && edge.Line == 3 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
				arg++
			}
		}
		if flow != 1 || arg != 1 {
			t.Errorf("parenthesized assignment facts = %d/%d, want 1/1", flow, arg)
		}
	}
}

// TestJSDynamicThisDoesNotBecomeAResolvedArgument checks a free function receiver.
func TestJSDynamicThisDoesNotBecomeAResolvedArgument(t *testing.T) {
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaScriptExtractorWithOptions(options).Extract("dynamic_this.js", []byte("function run() { sink(this); }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.To).Name == "sink" && edge.Line == 1 {
			t.Errorf("dynamic this acquired a confirmed argument source: %#v", edge)
		}
	}
}
