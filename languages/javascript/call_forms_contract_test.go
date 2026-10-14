package javascript

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSObjectAndClassCallableCallsKeepOwners checks calls found inside callable values.
func TestJSObjectAndClassCallableCallsKeepOwners(t *testing.T) {
	source := []byte("const widget = {\n" +
		"  go: function() { sink(1); client.send(2); client[key](3); new Item(); },\n" +
		"  arrow: () => sink(4),\n" +
		"};\n" +
		"class Box { act = () => sink(5); }\n")
	result, err := NewJavaScriptExtractor().Extract("call_forms.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"calls:go:2": 3, "instantiates:go:2": 1, "calls:closure@3:3": 1, "calls:act:5": 1}
	got := map[string]int{}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindClosure {
			owners[node.ID] = node.Name
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls && edge.Kind != basetypes.EdgeInstantiates {
			continue
		}
		owner := owners[edge.From]
		if owner == "" {
			continue
		}
		key := fmt.Sprintf("%s:%s:%d", edge.Kind, owner, edge.Line)
		got[key]++
	}
	for key, count := range want {
		if got[key] != count {
			t.Errorf("%s edges = %d, want %d; all: %#v", key, got[key], count, got)
		}
	}
}

// TestJSConstructorWithoutParenthesesHasZeroArity checks optional new arguments.
func TestJSConstructorWithoutParenthesesHasZeroArity(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("new_no_args.js", []byte("class Box {}\nfunction run() { const value = new Box; }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeInstantiates || edge.Line != 2 {
			continue
		}
		seen++
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "Box" || edge.ArgCount == nil || !edge.ArgCount.Contains(0) || edge.ArgCount.Contains(1) {
			t.Errorf("constructor arity = %#v", edge)
		}
	}
	if seen != 1 {
		t.Errorf("constructor facts = %d", seen)
	}
}
