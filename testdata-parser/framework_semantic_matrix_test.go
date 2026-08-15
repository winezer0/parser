package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsmgr"
)

func TestFrameworkRouteSemanticMatrix(t *testing.T) {
	cases := []struct {
		name      string
		path      string
		src       string
		framework string
		routePath string
		handler   string
	}{
		{
			name: "javascript-express", path: "routes.js", framework: basetypes.FrameworkExpress,
			routePath: "/users/{p1}", handler: "getUser",
			src: `function getUser(req, res) { return res; }
const app = express();
app.get("/users/:id", getUser);
`,
		},
		{
			name: "python-fastapi", path: "routes.py", framework: basetypes.FrameworkFastAPI,
			routePath: "/users/{p1}", handler: "get_user",
			src: `from fastapi import FastAPI
app = FastAPI()
@app.get("/users/{id}")
def get_user():
    return {"ok": True}
`,
		},
		{
			name: "go-gin", path: "routes.go", framework: basetypes.FrameworkGin,
			routePath: "/users/{p1}", handler: "getUser",
			src: `package routes
import "github.com/gin-gonic/gin"
func getUser(c *gin.Context) {}
func setup(r *gin.Engine) { r.GET("/users/:id", getUser) }
`,
		},
		{
			name: "java-spring", path: "routes.java", framework: basetypes.FrameworkSpring,
			routePath: "/api/users/{p1}", handler: "getUser",
			src: `import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
@RestController
@RequestMapping("/api")
class UserController {
    @GetMapping("/users/{id}")
    String getUser() { return "ok"; }
}
`,
		},
	}

	registry := tsmgr.NewRegistry()
	registry.RegisterAll()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			language, ok := registry.DetectLanguageContent(tc.path, []byte(tc.src))
			if !ok {
				t.Fatalf("language not detected for %s", tc.path)
			}
			extractor, ok := registry.GetByLanguage(language)
			if !ok {
				t.Fatalf("extractor not registered for %q", language)
			}
			result, err := extractor.Extract(tc.path, []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			var route *basetypes.Node
			for _, node := range result.Nodes {
				if node == nil || node.Kind != basetypes.KindEvent || node.Meta == nil {
					continue
				}
				if node.Meta[basetypes.MetaFramework] == tc.framework && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute && node.Meta[basetypes.MetaRoutePath] == tc.routePath {
					route = node
					break
				}
			}
			if route == nil {
				t.Fatalf("missing normalized route %s/%s; nodes=%#v", tc.framework, tc.routePath, result.Nodes)
			}
			if route.Meta[basetypes.MetaRouteMethod] != "GET" || route.Meta[basetypes.MetaHTTPMethod] != "GET" {
				t.Fatalf("route methods = %#v", route.Meta)
			}
			if tc.framework != basetypes.FrameworkSpring {
				handlers, ok := route.Meta[basetypes.MetaRouteHandlers].([]string)
				if !ok || !containsFrameworkHandler(handlers, tc.handler) {
					t.Fatalf("route handlers = %#v", route.Meta[basetypes.MetaRouteHandlers])
				}
			}
			var handler *basetypes.Node
			for _, node := range result.Nodes {
				if node != nil && node.Name == tc.handler && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) {
					handler = node
					break
				}
			}
			if handler == nil {
				t.Fatalf("missing route handler node %q", tc.handler)
			}
			if !hasFrameworkEdge(result.Edges, route.ID, handler.ID, basetypes.EdgeRouteDispatches) {
				t.Fatalf("missing route_dispatches %s -> %s; edges=%#v", route.ID, handler.ID, result.Edges)
			}
			if !hasFrameworkEdge(result.Edges, handler.ID, route.ID, basetypes.EdgeProvides) {
				t.Fatalf("missing provides %s -> %s; edges=%#v", handler.ID, route.ID, result.Edges)
			}
		})
	}
}

func containsFrameworkHandler(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func hasFrameworkEdge(edges []*basetypes.Edge, from, to string, kind basetypes.EdgeKind) bool {
	for _, edge := range edges {
		if edge != nil && edge.From == from && edge.To == to && edge.Kind == kind {
			return true
		}
	}
	return false
}
