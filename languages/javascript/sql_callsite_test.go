package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSSQLRPCFactsKeepCallableOwner checks SQL callsite ownership and location.
func TestJSSQLRPCFactsKeepCallableOwner(t *testing.T) {
	source := []byte("function load(client) { return client.rpc('get_users'); }\nclient.rpc('top_level');\n")
	result, err := NewJavaScriptExtractor().Extract("rpc.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaSQLFunction] == nil {
			continue
		}
		seen++
		if edge.Meta[basetypes.MetaSQLFunction] != "get_users" || basetypes.ToNodeFromID(edge.From).Name != "load" || edge.Line != 1 || edge.SourceCol <= 0 {
			t.Errorf("SQL callsite = %#v", edge)
		}
	}
	if seen != 1 {
		t.Errorf("SQL callsites = %d, want 1", seen)
	}
}

func TestJSSQLCallsitesKeepSameLineOwners(t *testing.T) {
	source := []byte("function first(client) { client.rpc('first_fn'); } function second(client) { client.rpc('second_fn'); }")
	result, err := NewJavaScriptExtractor().Extract("rpc.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	got := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			got[edge.Meta[basetypes.MetaSQLFunction].(string)] = edge.From
		}
	}
	if got["first_fn"] != owners["first"] || got["second_fn"] != owners["second"] {
		t.Fatalf("SQL owners=%v, want first=%s second=%s", got, owners["first"], owners["second"])
	}
}

func TestJSSQLCallsiteInsideFunctionExpressionUsesNestedOwner(t *testing.T) {
	const source = `function outer(client) { const nested = function inner() { client.rpc('nested_fn'); }; return nested; }`
	result, err := NewJavaScriptExtractor().Extract("rpc.js", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var outerID, nestedOwner string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			outerID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite && edge.Meta[basetypes.MetaSQLFunction] == "nested_fn" {
			nestedOwner = edge.From
		}
	}
	if outerID == "" || nestedOwner == "" || nestedOwner == outerID {
		t.Fatalf("outer=%q, nested SQL owner=%q, want a distinct nested callable", outerID, nestedOwner)
	}
}
