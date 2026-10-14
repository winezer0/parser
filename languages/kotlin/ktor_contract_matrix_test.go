package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinKtorRouteMethodMatrix separates static DSL routes from dynamic paths.
func TestKotlinKtorRouteMethodMatrix(t *testing.T) {
	const source = `import io.ktor.routing.*
fun routeHandler() {}
fun Application.module(id: String) {
 put("/put") {}
 delete("/delete") {}
 patch("/patch") {}
 head("/head") {}
 options("/options") {}
 get("/static", ::routeHandler)
 get("/dynamic/$id") {}
 get(DYNAMIC) {}
}`
	result, err := NewKotlinExtractor().Extract("Routes.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"http::PUT::/put": false, "http::DELETE::/delete": false, "http::PATCH::/patch": false, "http::HEAD::/head": false, "http::OPTIONS::/options": false, "http::GET::/static": false}
	got := map[string]int{}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkKtor {
			id, _ := node.Meta[basetypes.MetaContractID].(string)
			got[id]++
		}
	}
	if len(got) != len(want) {
		t.Fatalf("Ktor contracts = %#v", got)
	}
	for id := range want {
		if got[id] != 1 {
			t.Fatalf("Ktor contract %s count = %d", id, got[id])
		}
	}
}

// TestKotlinKtorRouteRequiresImportAndStaticPath rejects unproven DSL facts.
func TestKotlinKtorRouteRequiresImportAndStaticPath(t *testing.T) {
	sources := []string{
		`fun module() { get("/unimported") {} }`,
		`import io.ktor.routing.*
fun module(path: String) { get(path) {}; get("/interpolated/$path") {}; get() {} }`,
		`import io.ktor.routing.*
fun module() { route("/not-http") {}; get(DYNAMIC) {} }`,
	}
	for _, source := range sources {
		result, err := NewKotlinExtractor().Extract("Routes.kt", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range result.Nodes {
			if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkKtor {
				t.Fatalf("unproven route emitted: %#v", node.Meta)
			}
		}
	}
}

func TestKotlinKtorSameLineFunctionsKeepRouteOwners(t *testing.T) {
	const source = `import io.ktor.server.routing.*
fun first() { get("/first") {} } fun second() { post("/second") {} }
`
	result, err := NewKotlinExtractor().Extract("routes.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners, routes := map[string]string{}, map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkKtor {
			routes[node.Name] = node.ID
		}
	}
	got := map[string]string{}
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
