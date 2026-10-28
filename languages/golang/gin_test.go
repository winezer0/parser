package golang

import (
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoGinSameLineRegistrationsKeepDistinctLocations verifies source columns participate in route IDs.
func TestGoGinSameLineRegistrationsKeepDistinctLocations(t *testing.T) {
	source := []byte("package sample\nimport \"github.com/gin-gonic/gin\"\nfunc Setup(r *gin.Engine) { r.GET(\"/items\", first); r.GET(\"/items\", second) }\n")
	result, err := NewGoExtractor().Extract("routes.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var routes []*basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			routes = append(routes, node)
		}
	}
	if len(routes) != 2 {
		t.Fatalf("routes=%d, want two registrations", len(routes))
	}
	sort.Slice(routes, func(i, j int) bool { return routes[i].StartCol < routes[j].StartCol })
	if routes[0].StartCol != 29 || routes[1].StartCol != 53 || routes[0].ID == routes[1].ID {
		t.Fatalf("route locations: (%d,%d), IDs equal=%v", routes[0].StartCol, routes[1].StartCol, routes[0].ID == routes[1].ID)
	}
}

func TestGoGin_RouteDetection(t *testing.T) {
	src := []byte(`package foo

import "github.com/gin-gonic/gin"

func SetupRouter(gin *gin.Engine) {
	gin.GET("/users", handler)
	gin.POST("/users", createHandler)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) == 0 {
		t.Fatal("expected KindEvent node")
	}

	found := false
	for _, n := range events {
		if n.Name == "/users" {
			found = true
			// Verify canonical path
			if path, _ := n.Meta[basetypes.MetaPath].(string); path != "/users" {
				t.Errorf("Meta path: want /users, got %q", path)
			}
			// Verify contract_id
			if cid, _ := n.Meta[basetypes.MetaContractID].(string); cid == "" {
				t.Error("Meta contract_id: expected non-empty")
			}
			handlers, _ := n.Meta[basetypes.MetaRouteHandlers].([]string)
			if len(handlers) != 1 || handlers[0] != "handler" {
				t.Errorf("route handlers = %#v, want [handler]", handlers)
			}
			break
		}
	}
	if !found {
		t.Error("expected route '/users'")
	}
}

// TestGoGin_RouteRegistrationDoesNotEmitCall verifies that route registration is not a business call.
func TestGoGin_RouteRegistrationDoesNotEmitCall(t *testing.T) {
	src := []byte(`package foo

import "github.com/gin-gonic/gin"

func SetupRouter(router *gin.Engine) {
	router.GET("/users", handler)
}
func handler() {}
`)
	result, err := NewGoExtractor().Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range edgesOfKind(result.Edges, basetypes.EdgeCalls) {
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "GET" {
			t.Fatalf("route registration emitted EdgeCalls: %#v", edge)
		}
	}
}

// TestGoGin_ImportedHandlerPreservesQualifier verifies that route handlers retain their import alias.
func TestGoGin_ImportedHandlerPreservesQualifier(t *testing.T) {
	src := []byte(`package pkg

import (
	"github.com/gin-gonic/gin"
	unsafe "example.com/project/pkg/handler/unsafe"
)

func SetupRouter(e *gin.Engine) {
	e.GET("/unsafe/dig", unsafe.DigHost)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("pkg/router.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, edge := range edgesOfKind(result.Edges, basetypes.EdgeReads) {
		to := basetypes.ToNodeFromID(edge.To)
		if to.Name != "DigHost" {
			continue
		}
		found = true
		if to.NodeKind != basetypes.KindFunction {
			t.Fatalf("handler target kind = %q, want function", to.NodeKind)
		}
		if to.QualName != "unsafe.DigHost" || to.PkgName != "unsafe" {
			t.Fatalf("handler target = %#v, want qualified unsafe.DigHost", to)
		}
	}
	if !found {
		t.Fatal("expected reads edge for unsafe.DigHost")
	}
	var events []*basetypes.Node
	for _, node := range nodesOfKind(result.Nodes, basetypes.KindEvent) {
		if node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			events = append(events, node)
		}
	}
	if len(events) != 1 {
		t.Fatalf("route events = %d, want 1", len(events))
	}
	if contractID, _ := events[0].Meta[basetypes.MetaContractID].(string); contractID != "http::GET::/unsafe/dig" {
		t.Fatalf("route contract = %q, want http::GET::/unsafe/dig", contractID)
	}

	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction || node.Name != "SetupRouter" {
			continue
		}
		handlers, _ := node.Meta[basetypes.MetaGinHandlers].([]string)
		if len(handlers) != 1 || handlers[0] != "unsafe.DigHost" {
			t.Fatalf("gin handlers = %#v, want [unsafe.DigHost]", handlers)
		}
		return
	}
	t.Fatal("expected SetupRouter function node")
}

func TestGoGin_RouteCanonicalPaths(t *testing.T) {
	src := []byte(`package foo

import "github.com/gin-gonic/gin"

func SetupRouter(gin *gin.Engine) {
	gin.GET("/workspaces/:wid/tags/:tag", h)
	gin.POST("/users/<int:id>", h)
	gin.DELETE("/api/{name}", h)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) < 3 {
		t.Fatalf("expected >=3 KindEvent nodes, got %d", len(events))
	}

	cases := map[string]string{
		"GET":    "/workspaces/{p1}/tags/{p2}",
		"POST":   "/users/{p1}",
		"DELETE": "/api/{p1}",
	}
	cids := map[string]string{
		"GET":    "http::GET::/workspaces/{p1}/tags/{p2}",
		"POST":   "http::POST::/users/{p1}",
		"DELETE": "http::DELETE::/api/{p1}",
	}

	for _, n := range events {
		method, _ := n.Meta[basetypes.MetaHTTPMethod].(string)
		wantPath, ok := cases[method]
		if !ok {
			continue
		}
		if gotPath, _ := n.Meta[basetypes.MetaPath].(string); gotPath != wantPath {
			t.Errorf("%s path: want %q, got %q", method, wantPath, gotPath)
		}
		if wantCID, _ := cids[method]; wantCID != "" {
			if gotCID, _ := n.Meta[basetypes.MetaContractID].(string); gotCID != wantCID {
				t.Errorf("%s contract_id: want %q, got %q", method, wantCID, gotCID)
			}
		}
	}
}

func TestGoGin_NonGinIgnored(t *testing.T) {
	src := []byte(`package foo

func Process(data []byte) {
	fmt.Println("hello")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) > 0 {
		t.Errorf("expected no KindEvent nodes, got %d", len(events))
	}
}

func TestGoWebSocket_Detection(t *testing.T) {
	src := []byte(`package foo

func SetupWS() {
	HandleWebSocket("/ws", handler)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) == 0 {
		t.Fatal("expected KindEvent node")
	}

	found := false
	for _, n := range events {
		if n.Name == "/ws" {
			found = true
			if n.StartLine <= 0 || n.EndLine != n.StartLine {
				t.Fatalf("WebSocket route location = %d-%d, want a valid single-line location", n.StartLine, n.EndLine)
			}
			break
		}
	}
	if !found {
		t.Error("expected WebSocket route '/ws'")
	}
}

func TestGoWebSocket_UpgradeEventUsesResolvedID(t *testing.T) {
	src := []byte(`package foo

import "nhooyr.io/websocket"

func ServeWS() {
	websocket.Accept(nil, nil, nil)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	listens := edgesOfKind(result.Edges, basetypes.EdgeListensOn)
	if len(listens) == 0 {
		t.Fatal("expected EdgeListensOn edge")
	}
	if len(listens[0].To) >= len("UNRS::") && listens[0].To[:len("UNRS::")] == "UNRS::" {
		t.Fatalf("expected resolved WebSocket event target, got %q", listens[0].To)
	}
}
