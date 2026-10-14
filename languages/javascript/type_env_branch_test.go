package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSConditionalReceiverTypesDoNotCrossBranches checks branch-local evidence.
func TestJSConditionalReceiverTypesDoNotCrossBranches(t *testing.T) {
	source := []byte("class A { x = 0; } class B { x = 0; }\n" +
		"function run(flag) {\n" +
		"  let p = new A();\n" +
		"  if (flag) { p = new B(); p.x = 1; }\n" +
		"  else { p.x = 2; }\n" +
		"  p.x = 3;\n" +
		"}\n")
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("branches.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					if receiver, ok := node.Meta[basetypes.MetaReceiver].(string); ok {
						fields[receiver] = node.ID
					}
				}
			}
			if fields["A"] == "" || fields["B"] == "" {
				t.Fatalf("missing A.x/B.x: %#v", fields)
			}
			want := map[int]string{4: fields["B"], 5: fields["A"]}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeWrites || basetypes.ToNodeFromID(edge.From).Name != "run" {
					continue
				}
				seen[edge.Line]++
				if expected, ok := want[edge.Line]; ok && edge.To != expected {
					t.Errorf("line %d write = %#v, want %q", edge.Line, edge, expected)
				}
				if edge.Line == 6 && !basetypes.IsUnresolvedTarget(edge.To) {
					t.Errorf("merged write resolved to branch type: %#v", edge)
				}
			}
			for _, line := range []int{4, 5, 6} {
				if seen[line] != 1 {
					t.Errorf("line %d writes = %d", line, seen[line])
				}
			}
		})
	}
}

// TestJSNestedConditionalsDoNotLeakReceiverType checks nested merge boundaries.
func TestJSNestedConditionalsDoNotLeakReceiverType(t *testing.T) {
	source := []byte("class A { x = 0; } class B { x = 0; }\n" +
		"function run(flag, other) {\n" +
		"  let p = new A();\n" +
		"  if (flag) {\n" +
		"    if (other) { p = new B(); p.x = 1; }\n" +
		"    p.x = 2;\n" +
		"  }\n" +
		"  p.x = 3;\n" +
		"}\n")
	result, err := NewJavaScriptExtractor().Extract("nested_branch.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var bField string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "B" {
			bField = node.ID
		}
	}
	if bField == "" {
		t.Fatal("missing B.x")
	}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeWrites || basetypes.ToNodeFromID(edge.From).Name != "run" {
			continue
		}
		seen[edge.Line]++
		if edge.Line == 5 && edge.To != bField {
			t.Errorf("inner receiver = %#v", edge)
		}
		if (edge.Line == 6 || edge.Line == 8) && !basetypes.IsUnresolvedTarget(edge.To) {
			t.Errorf("nested type leaked at line %d: %#v", edge.Line, edge)
		}
	}
	for _, line := range []int{5, 6, 8} {
		if seen[line] != 1 {
			t.Errorf("line %d writes = %d", line, seen[line])
		}
	}
}

// TestJSLoopReceiverTypeDoesNotEscape checks optional loop execution.
func TestJSLoopReceiverTypeDoesNotEscape(t *testing.T) {
	source := []byte("class A { x = 0; } class B { x = 0; }\n" +
		"function run(flag) {\n" +
		"  let p = new A();\n" +
		"  while (flag) { p = new B(); p.x = 1; break; }\n" +
		"  p.x = 2;\n" +
		"}\n")
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("loop_receiver.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		var bField string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "x" && node.Meta[basetypes.MetaReceiver] == "B" {
				bField = node.ID
			}
		}
		if bField == "" {
			t.Fatal("missing B.x")
		}
		writes := map[int]int{}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeWrites || basetypes.ToNodeFromID(edge.From).Name != "run" {
				continue
			}
			writes[edge.Line]++
			if edge.Line == 4 && edge.To != bField {
				t.Errorf("inside loop write = %#v, want B.x", edge)
			}
			if edge.Line == 5 && !basetypes.IsUnresolvedTarget(edge.To) {
				t.Errorf("optional loop type escaped: %#v", edge)
			}
		}
		if writes[4] != 1 || writes[5] != 1 {
			t.Errorf("loop/after writes = %#v", writes)
		}
	}
}

// TestJSSwitchReceiverTypesDoNotCrossCases checks mutually exclusive cases.
func TestJSSwitchReceiverTypesDoNotCrossCases(t *testing.T) {
	source := []byte("class A { x = 0; } class B { x = 0; }\n" +
		"function run(which) {\n" +
		"  let p = new A();\n" +
		"  switch (which) {\n" +
		"    case 1: p = new B(); p.x = 1; break;\n" +
		"    default: p.x = 2;\n" +
		"  }\n" +
		"  p.x = 3;\n" +
		"}\n")
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("switch_receiver.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		fields := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindField && node.Name == "x" {
				if receiver, ok := node.Meta[basetypes.MetaReceiver].(string); ok {
					fields[receiver] = node.ID
				}
			}
		}
		seen := map[int]int{}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeWrites || basetypes.ToNodeFromID(edge.From).Name != "run" {
				continue
			}
			seen[edge.Line]++
			switch edge.Line {
			case 5:
				if edge.To != fields["B"] {
					t.Errorf("case 1 write = %#v, want B.x", edge)
				}
			case 6:
				if edge.To != fields["A"] {
					t.Errorf("default write = %#v, want A.x", edge)
				}
			case 8:
				if !basetypes.IsUnresolvedTarget(edge.To) {
					t.Errorf("switch type escaped: %#v", edge)
				}
			}
		}
		for _, line := range []int{5, 6, 8} {
			if seen[line] != 1 {
				t.Errorf("line %d writes = %d, want 1", line, seen[line])
			}
		}
	}
}

// TestJSSwitchFallthroughDoesNotGuessReceiver checks direct and fallen-through entries.
func TestJSSwitchFallthroughDoesNotGuessReceiver(t *testing.T) {
	source := []byte("class A { x = 0; } class B { x = 0; }\n" +
		"function run(which) {\n" +
		"  let p = new A();\n" +
		"  switch (which) {\n" +
		"    case 1: p = new B();\n" +
		"    case 2: p.x = 1; break;\n" +
		"  }\n" +
		"}\n")
	result, err := NewJavaScriptExtractor().Extract("switch_fallthrough.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	writes := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeWrites && edge.Line == 6 && basetypes.ToNodeFromID(edge.From).Name == "run" {
			writes++
			if !basetypes.IsUnresolvedTarget(edge.To) {
				t.Errorf("fall-through write guessed one receiver: %#v", edge)
			}
		}
	}
	if writes != 1 {
		t.Errorf("fall-through writes = %d, want 1", writes)
	}
}
