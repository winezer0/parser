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
	result, err := extractor.Extract("foo.go", src)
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
			break
		}
	}
	if !found {
		t.Error("expected route '/users'")
	}
}

func TestGoGin_NonGinIgnored(t *testing.T) {
	src := []byte(`package foo

func Process(data []byte) {
	fmt.Println("hello")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src)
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
	result, err := extractor.Extract("foo.go", src)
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
