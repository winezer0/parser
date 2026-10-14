package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustAxumRoutePreservesExplicitMethod checks an Axum method wrapper.
func TestRustAxumRoutePreservesExplicitMethod(t *testing.T) {
	src := []byte(`use axum::Router;
fn handler() {}
fn main() { let app = Router::new().route("/items", axum::routing::get(handler)); }`)
	result, err := NewRustExtractor().Extract("Axum.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkAxum {
			continue
		}
		seen = true
		if node.Name != "/items" || node.Meta[basetypes.MetaHTTPMethod] != "GET" {
			t.Errorf("Axum route=%+v", node)
		}
	}
	if !seen {
		t.Fatal("missing Axum route")
	}
}

// TestRustAxumRouteMethodMatrix checks supported static routing wrappers.
func TestRustAxumRouteMethodMatrix(t *testing.T) {
	for _, method := range []struct{ name, want string }{
		{"get", "GET"}, {"post", "POST"}, {"put", "PUT"}, {"delete", "DELETE"}, {"patch", "PATCH"}, {"head", "HEAD"}, {"options", "OPTIONS"},
	} {
		t.Run(method.name, func(t *testing.T) {
			source := `use axum::Router; fn handler() {} fn main() { Router::new().route("/item", axum::routing::` + method.name + `(handler)); }`
			result, err := NewRustExtractor().Extract("method.rs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := false
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkAxum {
					continue
				}
				if node.Meta[basetypes.MetaHTTPMethod] != method.want || node.Meta[basetypes.MetaContractID] != "http::"+method.want+"::/item" {
					t.Errorf("%s route=%+v", method.name, node)
				}
				seen = true
			}
			if !seen {
				t.Fatalf("missing %s route", method.name)
			}
		})
	}
}
