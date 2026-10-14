package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustAxumRawStringPathKeepsRoute checks raw literal path syntax.
func TestRustAxumRawStringPathKeepsRoute(t *testing.T) {
	const source = `use axum::Router;
fn handler() {}
fn main() {
    Router::new().route(r#"/raw/items"#, axum::routing::get(handler));
    Router::new().route(dynamic_path(), axum::routing::post(handler));
}`
	result, err := NewRustExtractor().Extract("raw_route.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkAxum {
			continue
		}
		if node.Name != "/raw/items" || node.Meta[basetypes.MetaHTTPMethod] != "GET" {
			t.Errorf("unexpected route=%+v", node)
		}
		seen = true
	}
	if !seen {
		t.Fatal("missing raw string Axum route")
	}
}
