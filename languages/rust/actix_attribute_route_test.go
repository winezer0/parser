package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustActixAttributeRouteBindsHandler checks route attributes and static paths.
func TestRustActixAttributeRouteBindsHandler(t *testing.T) {
	src := []byte(`use actix_web::get;
#[get("/users")]
async fn users() -> &'static str { "ok" }
#[get(PATH)]
async fn dynamic() -> &'static str { "ok" }`)
	result, err := NewRustExtractor().Extract("Routes.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "users" {
			owner = node.ID
		}
	}
	if owner == "" {
		t.Fatal("missing users function")
	}
	seen := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		for _, node := range result.Nodes {
			if node.ID != edge.To || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkActix {
				continue
			}
			seen++
			if node.Name != "/users" || node.Meta[basetypes.MetaHTTPMethod] != "GET" || edge.From != owner || edge.Line != 2 {
				t.Errorf("route=%+v edge=%+v", node, edge)
			}
		}
	}
	if seen != 1 {
		t.Fatalf("Actix routes=%d", seen)
	}
}

// TestRustActixMultipleAttributesShareHandler checks adjacent route attributes.
func TestRustActixMultipleAttributesShareHandler(t *testing.T) {
	src := []byte(`use actix_web::{get, post};
#[get("/read")]
#[post("/write")]
async fn handler() -> &'static str { "ok" }`)
	result, err := NewRustExtractor().Extract("Routes.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "handler" {
			owner = node.ID
		}
	}
	if owner == "" {
		t.Fatal("missing handler")
	}
	methods := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits || edge.From != owner {
			continue
		}
		for _, node := range result.Nodes {
			if node.ID != edge.To || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkActix {
				continue
			}
			method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
			methods[node.Name] = method
		}
	}
	if len(methods) != 2 || methods["/read"] != "GET" || methods["/write"] != "POST" {
		t.Fatalf("routes=%v", methods)
	}
}
