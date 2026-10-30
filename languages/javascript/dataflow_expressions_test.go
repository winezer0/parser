package javascript

import (
	"maps"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSFullOnlyCompositeArguments follows values through expression forms.
func TestJSFullOnlyCompositeArguments(t *testing.T) {
	source := []byte("function driver(input, other, cond) {\n" +
		"  sink([input]);\n" +
		"  sink({value: input});\n" +
		"  sink(`${input}`);\n" +
		"  sink(input + other);\n" +
		"  sink(cond ? input : other);\n" +
		"  sink(!input);\n" +
		"  sink(...[input]);\n" +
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
	for _, name := range []string{"input", "other", "cond"} {
		if params[name] == "" {
			t.Fatalf("missing parameter %q", name)
		}
	}
	want := map[int]map[string]bool{
		2: {"input": true}, 3: {"input": true}, 4: {"input": true},
		5: {"input": true, "other": true}, 6: {"input": true, "other": true},
		7: {"input": true}, 8: {"input": true},
	}
	seen := map[int]map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || basetypes.ToNodeFromID(edge.To).Name != "sink" {
			continue
		}
		if seen[edge.Line] == nil {
			seen[edge.Line] = map[string]bool{}
		}
		for name, id := range params {
			if edge.From == id {
				seen[edge.Line][name] = true
			}
		}
	}
	for line, expected := range want {
		if !maps.Equal(seen[line], expected) {
			t.Errorf("line %d sources = %#v, want %#v", line, seen[line], expected)
		}
	}
}

// TestJSAugmentedAssignmentKeepsParameterSource checks local update flow.
func TestJSAugmentedAssignmentKeepsParameterSource(t *testing.T) {
	source := []byte("function run(input) {\n  let total = 1;\n  total += input;\n  sink(total);\n}\n")
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
		{name: "full_only", options: func() pipeline.ExtractOptions {
			o := pipeline.FullValueFlowOptions()
			o.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return o
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("augmented.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var inputID, totalID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindParam && node.Name == "input" {
					inputID = node.ID
				}
				if node.Kind == basetypes.KindLocal && node.Name == "total" {
					totalID = node.ID
				}
			}
			if inputID == "" || totalID == "" {
				t.Fatalf("missing input/total IDs: %q %q", inputID, totalID)
			}
			flows, args := 0, 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.From == inputID && edge.To == totalID && edge.Line == 3 {
					flows++
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.From == totalID && basetypes.ToNodeFromID(edge.To).Name == "sink" && edge.Line == 4 {
					args++
				}
			}
			if flows != 1 || args != 1 {
				t.Errorf("augmented flow/arg = %d/%d, want 1/1", flows, args)
			}
		})
	}
}

// TestJSDestructuredCallResultKeepsReturnSource checks call-to-local flow.
func TestJSDestructuredCallResultKeepsReturnSource(t *testing.T) {
	source := []byte("function run(input) {\n  const {value} = source(input);\n  sink(value);\n}\n")
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
		{name: "full_only", options: func() pipeline.ExtractOptions {
			o := pipeline.FullValueFlowOptions()
			o.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return o
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("destructure_call.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var localID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindLocal && node.Name == "value" {
					localID = node.ID
				}
			}
			if localID == "" {
				t.Fatal("missing destructured local value")
			}
			returns, args := 0, 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReturnsTo && edge.To == localID && edge.Line == 2 && basetypes.ToNodeFromID(edge.From).Name == "source" {
					returns++
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.From == localID && edge.Line == 3 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
					args++
				}
			}
			if returns != 1 || args != 1 {
				t.Errorf("destructured returns/args = %d/%d, want 1/1", returns, args)
			}
		})
	}
}

// TestJSNestedDestructuringKeepsCallResult follows nested and rest bindings.
func TestJSNestedDestructuringKeepsCallResult(t *testing.T) {
	source := []byte("function run(input) {\n  const [first, {value: second}, ...rest] = source(input);\n  sink(first, second, rest);\n}\n")
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full_only", options: func() pipeline.ExtractOptions {
			o := pipeline.FullValueFlowOptions()
			o.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return o
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("nested_destructure.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			locals := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindLocal {
					locals[node.Name] = node.ID
				}
			}
			for _, name := range []string{"first", "second", "rest"} {
				if locals[name] == "" {
					t.Errorf("missing local %s", name)
				}
			}
			returns := map[string]int{}
			args := map[string]int{}
			for _, edge := range result.Edges {
				for name, id := range locals {
					if edge.Kind == basetypes.EdgeReturnsTo && edge.To == id && edge.Line == 2 && basetypes.ToNodeFromID(edge.From).Name == "source" {
						returns[name]++
					}
					if edge.Kind == basetypes.EdgeArgOf && edge.From == id && edge.Line == 3 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
						args[name]++
					}
				}
			}
			for _, name := range []string{"first", "second", "rest"} {
				if returns[name] != 1 || args[name] != 1 {
					t.Errorf("%s returns/args = %d/%d, want 1/1", name, returns[name], args[name])
				}
			}
		})
	}
}

// TestJSParenthesizedAndLiteralArgumentsKeepOneFact checks simple-flow handoff.
func TestJSParenthesizedAndLiteralArgumentsKeepOneFact(t *testing.T) {
	source := []byte("function run(input) {\n  sink(((input)));\n  sink(true, false, null);\n}\n")
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
		{name: "full_only", options: func() pipeline.ExtractOptions {
			o := pipeline.FullValueFlowOptions()
			o.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return o
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("literal_args.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var inputID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindParam && node.Name == "input" {
					inputID = node.ID
				}
			}
			if inputID == "" {
				t.Fatal("missing input parameter")
			}
			seen := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || basetypes.ToNodeFromID(edge.To).Name != "sink" {
					continue
				}
				if edge.Line == 2 && edge.From == inputID {
					seen["input"]++
				}
				if edge.Line == 3 {
					name := basetypes.ToNodeFromID(edge.From).Name
					seen[name]++
				}
			}
			for _, name := range []string{"input", "true", "false", "null"} {
				if seen[name] != 1 {
					t.Errorf("%s argument facts = %d, want 1", name, seen[name])
				}
			}
		})
	}
}

// TestJSDefaultAndRestParametersFlowToCalls checks callable parameter bindings.
func TestJSDefaultAndRestParametersFlowToCalls(t *testing.T) {
	source := []byte("function run(value = 1, ...rest) { sink(value, rest); }\n")
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("params_flow.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		params := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindParam {
				params[node.Name] = node.ID
				if node.Name == "rest" && (node.Meta[basetypes.MetaVariadic] != true || node.Meta[basetypes.MetaParameterKind] != basetypes.ParameterVarPositional || node.Meta[basetypes.MetaPosition] != 2) {
					t.Fatalf("rest parameter lost its declaration slot: %+v", node.Meta)
				}
			}
		}
		if params["value"] == "" || params["rest"] == "" {
			t.Fatalf("missing default/rest parameters: %#v", params)
		}
		seen := map[string]int{}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeArgOf || basetypes.ToNodeFromID(edge.To).Name != "sink" {
				continue
			}
			if edge.From == params["value"] {
				seen["value"]++
			}
			if edge.From == params["rest"] {
				seen["rest"]++
			}
		}
		if seen["value"] != 1 || seen["rest"] != 1 {
			t.Errorf("default/rest argument facts = %#v, want one each", seen)
		}
	}
}

// TestJSGeneratorYieldArgumentPreservesInput checks value flow through yield.
func TestJSGeneratorYieldArgumentPreservesInput(t *testing.T) {
	source := []byte("function* run(input) { sink(yield input); }\n")
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaScriptExtractorWithOptions(options).Extract("yield.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var inputID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
		}
	}
	if inputID == "" {
		t.Fatal("missing generator parameter")
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.From == inputID && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			seen++
		}
	}
	if seen != 1 {
		t.Errorf("yield argument facts = %d, want 1", seen)
	}
}

// TestJSDestructuringAssignmentPreservesCallSource checks an assignment pattern.
func TestJSDestructuringAssignmentPreservesCallSource(t *testing.T) {
	source := []byte("function run(input) {\n" +
		"  let value;\n" +
		"  ({value = input} = source(input));\n" +
		"  sink(value);\n" +
		"}\n")
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("pattern_assign.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		var localID string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindLocal && node.Name == "value" {
				localID = node.ID
			}
		}
		if localID == "" {
			t.Fatal("missing assigned local value")
		}
		returns, args := 0, 0
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReturnsTo && edge.To == localID && edge.Line == 3 && basetypes.ToNodeFromID(edge.From).Name == "source" {
				returns++
			}
			if edge.Kind == basetypes.EdgeArgOf && edge.From == localID && edge.Line == 4 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
				args++
			}
		}
		if returns != 1 || args != 1 {
			t.Errorf("assignment returns/args = %d/%d, want 1/1", returns, args)
		}
	}
}
