package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoReceiverFieldCallCarriesDeclaredFieldType(t *testing.T) {
	src := []byte(`package business
type UserService struct{}
func (service *UserService) Create(name string) {}
type UserController struct { service *UserService }
func (controller *UserController) Create(name string) {
	controller.service.Create(name)
}`)
	result, err := NewGoExtractor().Extract("controller.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 6 {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != "UserService" || edge.Meta[basetypes.MetaRecvField] != "service" {
			t.Fatalf("field call evidence = %#v", edge.Meta)
		}
		return
	}
	t.Fatal("field receiver call not found")
}

func TestGoNestedReceiverFieldCallDoesNotInventType(t *testing.T) {
	src := []byte(`package business
type UserController struct { group struct { service *UserService } }
type UserService struct{}
func (service *UserService) Create() {}
func (controller *UserController) Create() {
	controller.group.service.Create()
}`)
	result, err := NewGoExtractor().Extract("controller.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 {
			if _, exists := edge.Meta[basetypes.MetaReceiverType]; exists {
				t.Fatalf("nested field call invented receiver type: %#v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("nested field receiver call not found")
}

// TestGoCallerReceiverTypeUsesNodeFallback verifies receiver typing remains available without a fact index.
func TestGoCallerReceiverTypeUsesNodeFallback(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "receiver", Meta: map[string]any{basetypes.MetaReceiver: "*Controller"}},
		{ID: "type", TypeName: "*Service"},
	}}
	if got := goCallerReceiverType("receiver", result); got != "Controller" {
		t.Fatalf("metadata receiver type = %q, want Controller", got)
	}
	if got := goCallerReceiverType("type", result); got != "Service" {
		t.Fatalf("node type receiver type = %q, want Service", got)
	}
	if got := goCallerReceiverType("missing", result); got != "" {
		t.Fatalf("missing receiver type = %q, want empty", got)
	}
}
