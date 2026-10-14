package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustAxumSameLineRoutesKeepCallableOwner checks route emission ownership.
func TestRustAxumSameLineRoutesKeepCallableOwner(t *testing.T) {
	const source = `use axum::Router;
fn first() { Router::new().route("/first", axum::routing::get(first)); } fn second() { Router::new().route("/second", axum::routing::post(second)); }`
	result, err := NewRustExtractor().Extract("axum_same_line.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	routes := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkAxum {
			routes[node.Name] = node.ID
		}
	}
	if owners["first"] == "" || owners["second"] == "" || routes["/first"] == "" || routes["/second"] == "" {
		t.Fatalf("owners=%v routes=%v", owners, routes)
	}
	for route, owner := range map[string]string{"/first": "first", "/second": "second"} {
		found := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeEmits || edge.To != routes[route] {
				continue
			}
			found = true
			if edge.From != owners[owner] {
				t.Errorf("%s owner=%q, want %q", route, edge.From, owners[owner])
			}
		}
		if !found {
			t.Errorf("missing %s route emission", route)
		}
	}
}
