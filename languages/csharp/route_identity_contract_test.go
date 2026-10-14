package csharp

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
)

// TestCSharpEndpointFilterForms preserves ordered type and instance filter evidence.
func TestCSharpEndpointFilterForms(t *testing.T) {
	const source = `app.MapGet("/filtered", Handler).AddEndpointFilter<AuthFilter>().AddEndpointFilter(filters.Trace);
app.MapGet("/plain", Handler);`
	result, err := NewCSharpExtractor().Extract("filters.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		if node.Meta[basetypes.MetaPath] == "/filtered" {
			seen = true
			if !reflect.DeepEqual(node.Meta[basetypes.MetaRouteMiddlewares], []string{"AuthFilter", "filters.Trace"}) {
				t.Errorf("filters=%v", node.Meta)
			}
		} else if node.Meta[basetypes.MetaRouteMiddlewares] != nil {
			t.Errorf("filter leaked to plain route: %v", node.Meta)
		}
	}
	if !seen {
		t.Fatal("missing filtered route")
	}
}

// TestCSharpMultiMethodRoutesKeepSeparateIdentities preserves every HTTP method at one source occurrence.
func TestCSharpMultiMethodRoutesKeepSeparateIdentities(t *testing.T) {
	for name, source := range map[string]string{
		"minimal": `app.MapMethods("/items", new[] { "GET", "POST" }, Handler);`,
		"azure": `class Functions {
 public void Run([HttpTrigger(AuthorizationLevel.Anonymous, "get", "post", Route="items")] object req) {}
}`,
	} {
		t.Run(name, func(t *testing.T) {
			result, err := NewCSharpExtractor().Extract("routes.cs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]string{}
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
					continue
				}
				method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
				if node.Meta[basetypes.MetaContractID] != graphrelations.BuildContractID("http", method, "/items") {
					t.Errorf("contract=%v", node.Meta)
				}
				seen[method] = node.ID
			}
			if seen["GET"] == "" || seen["POST"] == "" || seen["GET"] == seen["POST"] {
				t.Fatalf("route identities=%v", seen)
			}
		})
	}
}
