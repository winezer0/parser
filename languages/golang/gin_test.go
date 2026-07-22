package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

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
			break
		}
	}
	if !found {
		t.Error("expected route '/users'")
	}
}

func TestGoGin_RouteCanonicalPaths(t *testing.T) {
	src := []byte(`package foo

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
