package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustActixBuilderRoutesPreserveMethodAndHandler checks resource-builder route facts.
func TestRustActixBuilderRoutesPreserveMethodAndHandler(t *testing.T) {
	const source = `use actix_web::web;
fn list() {}
fn configure() {
    web::resource("/items").route(web::head().to(list));
    web::resource("/options").route(web::options().to(list));
}
`
	result, err := NewRustExtractor().Extract("builder.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	routes := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkActix {
			routes[node.Name], _ = node.Meta[basetypes.MetaHTTPMethod].(string)
		}
	}
	if routes["/items"] != "HEAD" || routes["/options"] != "OPTIONS" || len(routes) != 2 {
		t.Fatalf("routes=%v", routes)
	}
}

func TestRustActixBuilderRoutesUseByteRangeOwners(t *testing.T) {
	const source = `use actix_web::web;
fn first() { web::resource("/first").route(web::get().to(handler)); } fn second() { web::resource("/second").route(web::post().to(handler)); }
fn handler() {}
`
	result, err := NewRustExtractor().Extract("same_line.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := make(map[string]string)
	routes := make(map[string]string)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkActix {
			routes[node.Name] = node.ID
		}
	}
	got := make(map[string]string)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		for path, routeID := range routes {
			if edge.To == routeID {
				got[path] = edge.From
			}
		}
	}
	if got["/first"] != owners["first"] || got["/second"] != owners["second"] {
		t.Fatalf("route owners=%v, want first=%s second=%s", got, owners["first"], owners["second"])
	}
}
