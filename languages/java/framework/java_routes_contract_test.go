package framework_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	java "github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaSpringRouteStaticEvidence checks that dynamic annotations do not create confirmed routes.
func TestJavaSpringRouteStaticEvidence(t *testing.T) {
	tests := []struct {
		name       string
		code       string
		wantPath   string
		wantMethod string
	}{
		{name: "literal", code: `@GetMapping("/items")`, wantPath: "/items", wantMethod: "GET"},
		{name: "dynamic path", code: `@GetMapping(path = BASE)`},
		{name: "similarly named annotation", code: `@GetMappingX("/fake")`},
		{name: "request method", code: `@RequestMapping(path = "/items", method = RequestMethod.POST)`, wantPath: "/items", wantMethod: "POST"},
		{name: "dynamic method", code: `@RequestMapping(path = "/items", method = selectedMethod)`},
		{name: "unrelated imported annotation", code: `@OtherMapping("/fake")`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("import org.springframework.web.bind.annotation.GetMapping;\nimport org.springframework.web.bind.annotation.RequestMapping;\nimport org.springframework.web.bind.annotation.RequestMethod;\nimport other.OtherMapping;\nclass Controller {\n  static final String BASE = \"/dynamic\";\n  " + tc.code + "\n  String handle() { return \"ok\"; }\n}")
			result, err := java.NewJavaExtractor().Extract("Controller.java", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var routes int
			for _, node := range result.Nodes {
				if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
					continue
				}
				routes++
				if node.Meta[basetypes.MetaPath] != tc.wantPath || node.Meta[basetypes.MetaHTTPMethod] != tc.wantMethod {
					t.Errorf("route path=%v method=%v, want %q %q", node.Meta[basetypes.MetaPath], node.Meta[basetypes.MetaHTTPMethod], tc.wantPath, tc.wantMethod)
				}
			}
			if tc.wantPath == "" && routes != 0 {
				t.Fatalf("unexpected confirmed routes: %d", routes)
			}
			if tc.wantPath != "" && routes != 1 {
				t.Fatalf("confirmed routes=%d, want one", routes)
			}
		})
	}
}

// TestJavaSpringRouteRejectsUnrelatedMethodEnum keeps local enum values unresolved.
func TestJavaSpringRouteRejectsUnrelatedMethodEnum(t *testing.T) {
	src := []byte(`import org.springframework.web.bind.annotation.RequestMapping;
enum RequestMethod { POST }
class Controller {
 @RequestMapping(path = "/items", method = RequestMethod.POST)
 String handle() { return "ok"; }
}`)
	result, err := java.NewJavaExtractor().Extract("Controller.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			t.Errorf("local enum produced a confirmed Spring route: %#v", node.Meta)
		}
	}
}

// TestJavaSpringRouteAnnotationForms checks exact Spring import and method forms.
func TestJavaSpringRouteAnnotationForms(t *testing.T) {
	tests := []struct{ name, imports, annotation, contract string }{
		{"wildcard", "import org.springframework.web.bind.annotation.*;", `@PatchMapping("/items")`, "http::PATCH::/items"},
		{"fully qualified", "", `@org.springframework.web.bind.annotation.DeleteMapping("/items")`, "http::DELETE::/items"},
		{"default request method", "import org.springframework.web.bind.annotation.RequestMapping;", `@RequestMapping("/items")`, "http::ANY::/items"},
		{"unsupported enum", "import org.springframework.web.bind.annotation.*;", `@RequestMapping(path="/items", method={RequestMethod.GET, CUSTOM})`, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(tc.imports + "\nclass C {\n" + tc.annotation + "\nString serve() { return \"ok\"; }\n}")
			result, err := java.NewJavaExtractor().Extract("C.java", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var contracts []string
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
					contracts = append(contracts, node.Meta[basetypes.MetaContractID].(string))
				}
			}
			if tc.contract == "" && len(contracts) != 0 {
				t.Errorf("unexpected routes: %v", contracts)
			}
			if tc.contract != "" && (len(contracts) != 1 || contracts[0] != tc.contract) {
				t.Errorf("routes=%v, want %s", contracts, tc.contract)
			}
		})
	}
}

// TestJavaSpringRouteMethodArrays checks distinct method identities and static prefix evidence.
func TestJavaSpringRouteMethodArrays(t *testing.T) {
	tests := []struct {
		name            string
		classAnnotation string
		wantPaths       []string
	}{
		{name: "literal class prefix", classAnnotation: `@RequestMapping("/api")`, wantPaths: []string{"/api/items", "/api/items"}},
		{name: "relative class prefix", classAnnotation: `@RequestMapping("api")`, wantPaths: []string{"/api/items", "/api/items"}},
		{name: "dynamic class prefix", classAnnotation: `@RequestMapping(BASE)`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []struct {
				name string
				opts pipeline.ExtractOptions
			}{
				{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
			} {
				t.Run(mode.name, func(t *testing.T) {
					src := []byte("import org.springframework.web.bind.annotation.RequestMapping;\nimport org.springframework.web.bind.annotation.RequestMethod;\n" + tc.classAnnotation + "\nclass Controller {\n static final String BASE = \"/dynamic\";\n @RequestMapping(path = \"/items\", method = {RequestMethod.GET, RequestMethod.POST})\n String handle() { return \"ok\"; }\n}")
					result, err := java.NewJavaExtractorWithOptions(mode.opts).Extract("Controller.java", src, nil)
					if err != nil {
						t.Fatal(err)
					}
					var actual []string
					ids := map[string]bool{}
					for _, node := range result.Nodes {
						if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
							continue
						}
						actual = append(actual, node.Meta[basetypes.MetaPath].(string))
						method := node.Meta[basetypes.MetaHTTPMethod].(string)
						if node.Meta[basetypes.MetaContractID] != graphrelations.BuildContractID("http", method, node.Meta[basetypes.MetaPath].(string)) {
							t.Errorf("bad contract ID for %s", method)
						}
						if ids[node.ID] {
							t.Errorf("duplicate route ID %s", node.ID)
						}
						ids[node.ID] = true
					}
					if len(actual) != len(tc.wantPaths) {
						t.Fatalf("routes=%v, want %v", actual, tc.wantPaths)
					}
					for i := range actual {
						if actual[i] != tc.wantPaths[i] {
							t.Errorf("route %d = %s, want %s", i, actual[i], tc.wantPaths[i])
						}
					}
					if len(tc.wantPaths) > 0 {
						provides := map[string]bool{}
						for _, edge := range result.Edges {
							if edge != nil && edge.Kind == basetypes.EdgeProvides && ids[edge.To] {
								provides[edge.To] = true
							}
						}
						if len(provides) != len(ids) {
							t.Errorf("provides edges=%d, route IDs=%d: routes=%#v edges=%#v", len(provides), len(ids), ids, provides)
						}
					}
				})
			}
		})
	}
}

// TestJavaSpringRootAndPathParameters checks root and templated contracts.
func TestJavaSpringRootAndPathParameters(t *testing.T) {
	const source = `import org.springframework.web.bind.annotation.GetMapping;
class Controller {
 @GetMapping String root() { return "ok"; }
 @GetMapping("/users/{id}") String user() { return "ok"; }
}`
	result, err := java.NewJavaExtractor().Extract("Controller.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"/": "http::GET::/", "/users/{p1}": "http::GET::/users/{p1}"}
	seen := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		path, _ := node.Meta[basetypes.MetaPath].(string)
		if contract, ok := want[path]; ok {
			if node.Meta[basetypes.MetaContractID] != contract {
				t.Errorf("path %q contract=%v", path, node.Meta[basetypes.MetaContractID])
			}
			seen[path] = true
		}
	}
	for path := range want {
		if !seen[path] {
			t.Errorf("missing route %q", path)
		}
	}
}

// TestJavaSpringMethodArrayEvidence keeps only distinct, statically proven HTTP methods.
func TestJavaSpringMethodArrayEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, methods string
		want          []string
	}{
		{"duplicate", "{RequestMethod.GET, RequestMethod.GET, RequestMethod.POST}", []string{"GET", "POST"}},
		{"qualified", "org.springframework.web.bind.annotation.RequestMethod.DELETE", []string{"DELETE"}},
		{"unknown member", "{RequestMethod.GET, RequestMethod.CUSTOM}", nil},
		{"local qualifier", "OtherMethod.GET", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestMethod;
class C {
 @RequestMapping(path="/items", method=` + tc.methods + `)
 void handle() {}
}`
			result, err := java.NewJavaExtractor().Extract("C.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
					got = append(got, node.Meta[basetypes.MetaHTTPMethod].(string))
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("methods=%v, want %v", got, tc.want)
			}
			for i, method := range got {
				if method != tc.want[i] {
					t.Errorf("method %d=%q, want %q", i, method, tc.want[i])
				}
			}
		})
	}
}
