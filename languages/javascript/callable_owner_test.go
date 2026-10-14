package javascript

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSSameLineFunctionExpressionCallsUseDistinctOwners checks byte-level ownership.
func TestJSSameLineFunctionExpressionCallsUseDistinctOwners(t *testing.T) {
	source := []byte(`function outer() { const a = function(x) { sink(x); }, b = function(y) { sink(y); }; }`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("same_line_callbacks.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			type positioned struct {
				col int
				id  string
			}
			var owners, calls []positioned
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure {
					owners = append(owners, positioned{col: node.StartCol, id: node.ID})
				}
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "sink" {
					calls = append(calls, positioned{col: edge.SourceCol, id: edge.From})
				}
			}
			sort.Slice(owners, func(i, j int) bool { return owners[i].col < owners[j].col })
			sort.Slice(calls, func(i, j int) bool { return calls[i].col < calls[j].col })
			if len(owners) != 2 || len(calls) != 2 {
				t.Fatalf("owners=%#v calls=%#v, want two each", owners, calls)
			}
			for i := range calls {
				if calls[i].id != owners[i].id || calls[i].col == 0 {
					t.Errorf("call %d = %#v, want owner %q", i, calls[i], owners[i].id)
				}
			}
		})
	}
}

// TestJSNestedArrowCallUsesItsClosureOwner prevents outer function-expression attribution.
func TestJSNestedArrowCallUsesItsClosureOwner(t *testing.T) {
	source := []byte(`function outer() {
    const callback = function(value) {
        const nested = () => sink(value);
        sink(value);
    };
}`)
	result, err := NewJavaScriptExtractor().Extract("nested_callback.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[int]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			owners[node.StartLine] = node.ID
		}
	}
	if owners[2] == "" || owners[3] == "" {
		t.Fatalf("missing closure nodes: %#v", owners)
	}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "sink" {
			continue
		}
		seen[edge.Line]++
		want := owners[2]
		if edge.Line == 3 {
			want = owners[3]
		}
		if edge.From != want {
			t.Errorf("line %d owner = %q, want %q", edge.Line, edge.From, want)
		}
	}
	if seen[3] != 1 || seen[4] != 1 {
		t.Errorf("calls by line = %#v, want one each", seen)
	}
}

// TestJSSameLineArrowDoesNotReplaceOuterOwner rejects a range-based closure alias.
func TestJSSameLineArrowDoesNotReplaceOuterOwner(t *testing.T) {
	source := []byte(`function outer(){ const callback = (() => { sink(1); }); sink(2); }`)
	result, err := NewJavaScriptExtractor().Extract("same_line_arrow.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var outerID, closureID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			outerID = node.ID
		}
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	if outerID == "" || closureID == "" {
		t.Fatalf("missing outer/closure: %q %q", outerID, closureID)
	}
	type positioned struct {
		col int
		id  string
	}
	var calls []positioned
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			calls = append(calls, positioned{col: edge.SourceCol, id: edge.From})
		}
	}
	sort.Slice(calls, func(i, j int) bool { return calls[i].col < calls[j].col })
	if len(calls) != 2 || calls[0].id != closureID || calls[1].id != outerID {
		t.Errorf("same-line calls = %#v, want closure then outer", calls)
	}
	var arguments []positioned
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.To).Name == "sink" {
			caller, _ := edge.Meta[basetypes.MetaCallerCallable].(string)
			arguments = append(arguments, positioned{col: edge.SourceCol, id: caller})
		}
	}
	sort.Slice(arguments, func(i, j int) bool { return arguments[i].col < arguments[j].col })
	if len(arguments) != 2 || arguments[0].id != closureID || arguments[1].id != outerID {
		t.Errorf("same-line argument owners = %#v, want closure then outer", arguments)
	}
}
