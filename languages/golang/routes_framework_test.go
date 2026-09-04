package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoRouteFrameworkIdentity verifies receiver-backed framework classification.
func TestGoRouteFrameworkIdentity(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		framework string
		path      string
		method    string
	}{
		{"gin", `package p; import "github.com/gin-gonic/gin"; func h(*gin.Context){}; func f(r *gin.Engine){ r.GET("/gin", h) }`, basetypes.FrameworkGin, "/gin", "GET"},
		{"echo", `package p; import "github.com/labstack/echo/v4"; func h(){}; func f(e *echo.Echo){ e.GET("/echo", h) }`, basetypes.FrameworkEcho, "/echo", "GET"},
		{"chi", `package p; import "github.com/go-chi/chi/v5"; func h(){}; func f(r chi.Router){ r.Get("/chi", h) }`, basetypes.FrameworkChi, "/chi", "GET"},
		{"fiber", `package p; import "github.com/gofiber/fiber/v2"; func h(){}; func f(){ app := fiber.New(); app.Get("/fiber", h) }`, basetypes.FrameworkFiber, "/fiber", "GET"},
		{"net-http-pattern", `package p; import "net/http"; func h(http.ResponseWriter,*http.Request){}; func f(){ http.HandleFunc("GET /std", h) }`, basetypes.FrameworkNetHTTP, "/std", "GET"},
		{"net-http-path", `package p; import "net/http"; func h(http.ResponseWriter,*http.Request){}; func f(){ http.HandleFunc("/std", h) }`, basetypes.FrameworkNetHTTP, "/std", "ANY"},
		{"net-http-raw", "package p; import \"net/http\"; func h(http.ResponseWriter,*http.Request){}; func f(){ http.HandleFunc(`GET /raw`, h) }", basetypes.FrameworkNetHTTP, "/raw", "GET"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractor().Extract("routes.go", []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			routeFound := false
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute && node.Meta[basetypes.MetaFramework] == test.framework && node.Meta[basetypes.MetaPath] == test.path {
					if node.Meta[basetypes.MetaHTTPMethod] != test.method {
						t.Fatalf("route %s method = %v, want %s", test.path, node.Meta[basetypes.MetaHTTPMethod], test.method)
					}
					if node.StartLine <= 0 || node.EndLine != node.StartLine {
						t.Fatalf("route %s location = %d-%d, want a valid single-line location", test.path, node.StartLine, node.EndLine)
					}
					routeFound = true
				}
			}
			if !routeFound {
				t.Fatalf("missing %s route %s", test.framework, test.path)
			}
		})
	}
}

func TestGoNetHTTPRejectsInvalidMethodPattern(t *testing.T) {
	source := []byte(`package p
import "net/http"
func h(http.ResponseWriter, *http.Request) {}
func f() { http.HandleFunc("GET users", h) }`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNetHTTP && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			t.Fatalf("unexpected invalid net/http route: %#v", node.Meta)
		}
	}
}

// TestGoRouteDoesNotGuessGinFromMethodName rejects unsupported method-only guesses.
func TestGoRouteDoesNotGuessGinFromMethodName(t *testing.T) {
	source := []byte(`package p; func h(){}; type Router struct{}; func (Router) GET(string, func()){}; func f(r Router){ r.GET("/wrong", h) }`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			t.Fatalf("unexpected guessed route: %#v", node.Meta)
		}
	}
}

func TestGoRouteRejectsLookalikeFrameworkImport(t *testing.T) {
	source := []byte(`package p; import "example.com/gin-gonic/gin"; func h(){}; func f(r *gin.Engine){ r.GET("/wrong", h) }`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			t.Fatalf("unexpected route from lookalike import: %#v", node.Meta)
		}
	}
}

// TestGoRouteGroupPrefixesRemainRouterFacts keeps composition separate from raw routes.
func TestGoRouteGroupPrefixesRemainRouterFacts(t *testing.T) {
	source := []byte(`package p
import "github.com/gin-gonic/gin"
func h(*gin.Context){}
func f(r *gin.Engine){
  api := r.Group("/api")
  users := api.Group("/users")
  users.GET("/:id", h)
  r.GET("/health", h)
}`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantRoutes := map[string]bool{"/{p1}": false, "/health": false}
	wantGroups := map[string]bool{"/api": false, "/users": false}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta == nil {
			continue
		}
		path, _ := node.Meta[basetypes.MetaPath].(string)
		if node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			if _, ok := wantRoutes[path]; ok {
				wantRoutes[path] = true
			}
		}
		if node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationGroup {
			if _, ok := wantGroups[path]; ok {
				wantGroups[path] = true
			}
		}
	}
	for path, found := range wantRoutes {
		if !found {
			t.Fatalf("missing raw route %s", path)
		}
	}
	for path, found := range wantGroups {
		if !found {
			t.Fatalf("missing group fact %s", path)
		}
	}
}

// TestGoRouterFactsSeparateMiddlewareAndHandler verifies participant roles.
func TestGoRouterFactsSeparateMiddlewareAndHandler(t *testing.T) {
	source := []byte(`package p
import "github.com/gin-gonic/gin"
func middleware(*gin.Context){}
func handler(*gin.Context){}
func setup(){
  root := gin.New()
  api := root.Group("/api")
  api.GET("/users", middleware, handler)
}`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	operations := map[string]bool{}
	for _, node := range result.Nodes {
		if node == nil || node.Meta == nil {
			continue
		}
		if operation, _ := node.Meta[basetypes.MetaRouterOperation].(string); operation != "" {
			operations[operation] = true
		}
		if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		handlers, _ := node.Meta[basetypes.MetaRouteHandlers].([]string)
		middlewares, _ := node.Meta[basetypes.MetaRouteMiddlewares].([]string)
		if len(handlers) != 1 || handlers[0] != "handler" || len(middlewares) != 1 || middlewares[0] != "middleware" {
			t.Fatalf("participants handlers=%#v middleware=%#v", handlers, middlewares)
		}
	}
	if !operations[basetypes.RouterOperationCreate] || !operations[basetypes.RouterOperationGroup] || !operations[basetypes.RouterOperationRoute] {
		t.Fatalf("router operations = %#v", operations)
	}
}

func TestGoRouterFactEdgesUseEmittedScopeSources(t *testing.T) {
	source := []byte(`package p
import "github.com/gin-gonic/gin"
func setup() { root := gin.New(); root.GET("/users", handler) }
func handler(*gin.Context) {}`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	nodesByID := make(map[string]*basetypes.Node, len(result.Nodes))
	for _, node := range result.Nodes {
		if node != nil {
			nodesByID[node.ID] = node
		}
	}
	checked := false
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeEmits {
			continue
		}
		target := nodesByID[edge.To]
		if target == nil || target.Meta[basetypes.MetaEventKind] != basetypes.EventKindRouterFact {
			continue
		}
		sourceNode := nodesByID[edge.From]
		if sourceNode == nil || !basetypes.IsScopeNodeKind(sourceNode.Kind) {
			t.Fatalf("router fact source is not an emitted scope node: %#v", edge)
		}
		checked = true
	}
	if !checked {
		t.Fatal("expected a router fact EdgeEmits edge")
	}
}

// TestGoRouterFactPreservesDynamicPath verifies unresolved path evidence is retained.
func TestGoRouterFactPreservesDynamicPath(t *testing.T) {
	source := []byte(`package p
import "github.com/gin-gonic/gin"
func handler(*gin.Context){}
func path() string { return "/users" }
func setup(r *gin.Engine){ dynamic := path(); r.GET(dynamic, handler) }`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Meta != nil && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRouterFact && node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationRoute {
			if node.Meta[basetypes.MetaRouterRawPath] == "dynamic" && node.Meta[basetypes.MetaRouterResolutionState] == basetypes.RouterResolutionDynamic {
				return
			}
		}
	}
	t.Fatal("missing dynamic route fact")
}

// TestGoChiRouteClosureCreatesScopedGroupFact verifies chi closure router identity.
func TestGoChiRouteClosureCreatesScopedGroupFact(t *testing.T) {
	source := []byte(`package p
import "github.com/go-chi/chi/v5"
func setup(root chi.Router) {
  root.Route("/api", func(api chi.Router) {
    api.Get("/users", listUsers)
  })
}`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node == nil || node.Meta == nil || node.Meta[basetypes.MetaRouterOperation] != basetypes.RouterOperationGroup {
			continue
		}
		if node.Meta[basetypes.MetaRouterSymbol] == "api" && node.Meta[basetypes.MetaRouterParent] == "root" {
			return
		}
	}
	t.Fatal("missing chi.Route closure group fact")
}

// TestGoEchoAndFiberGroupsSeparateMiddleware verifies group facts and route participants.
func TestGoEchoAndFiberGroupsSeparateMiddleware(t *testing.T) {
	tests := []struct {
		name, source, framework, handler, middleware string
	}{
		{"echo", `package p
import "github.com/labstack/echo/v4"
func setup(e *echo.Echo) { api := e.Group("/api"); api.GET("/users", handler, middleware) }`, basetypes.FrameworkEcho, "handler", "middleware"},
		{"fiber", `package p
import "github.com/gofiber/fiber/v2"
func setup() { app := fiber.New(); api := app.Group("/api"); api.Get("/users", middleware, handler) }`, basetypes.FrameworkFiber, "handler", "middleware"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractor().Extract("routes.go", []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var group, route bool
			for _, node := range result.Nodes {
				if node == nil || node.Meta == nil || node.Meta[basetypes.MetaFramework] != test.framework {
					continue
				}
				group = group || node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationGroup
				if node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
					handlers, _ := node.Meta[basetypes.MetaRouteHandlers].([]string)
					middlewares, _ := node.Meta[basetypes.MetaRouteMiddlewares].([]string)
					route = len(handlers) == 1 && handlers[0] == test.handler && len(middlewares) == 1 && middlewares[0] == test.middleware
				}
			}
			if !group || !route {
				t.Fatalf("group=%v route participants=%v", group, route)
			}
		})
	}
}

// TestGoChiMountAndWithFacts verifies composition operations beyond Route.
func TestGoChiMountAndWithFacts(t *testing.T) {
	source := []byte(`package p
import "github.com/go-chi/chi/v5"
func setup(root chi.Router, admin chi.Router) {
  secured := root.With(auth)
  secured.Get("/users", handler)
  root.Mount("/admin", admin)
}`)
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{basetypes.RouterOperationWith: false, basetypes.RouterOperationMount: false}
	for _, node := range result.Nodes {
		if node != nil && node.Meta != nil && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkChi {
			if operation, ok := node.Meta[basetypes.MetaRouterOperation].(string); ok {
				if _, exists := want[operation]; exists {
					want[operation] = true
				}
			}
		}
	}
	for operation, found := range want {
		if !found {
			t.Fatalf("missing chi operation %s", operation)
		}
	}
}
