package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPythonReceiverFieldCallCarriesConstructorParamType(t *testing.T) {
	src := []byte(`class UserService:
    def create(self, name: str) -> None:
        pass

class UserController:
    def __init__(self, service: UserService):
        self.service = service

    def create(self, name: str) -> None:
        self.service.create(name)
`)
	result, err := NewPythonExtractor().Extract("controller.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		target := basetypes.ToNodeFromID(edge.To)
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 10 || target.Name != "create" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverType] != "UserService" {
			t.Fatalf("field call evidence = %#v", edge.Meta)
		}
		return
	}
	t.Fatal("field receiver call not found")
}

func TestPythonReceiverFieldCallRequiresMatchingAssignment(t *testing.T) {
	src := []byte(`class UserController:
    def __init__(self, service: UserService, fallback):
        self.service = fallback

    def create(self, name: str) -> None:
        self.service.create(name)
`)
	result, err := NewPythonExtractor().Extract("controller.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 {
			if _, exists := edge.Meta[basetypes.MetaReceiverType]; exists {
				t.Fatalf("mismatched assignment invented receiver type: %#v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("field receiver call not found")
}
