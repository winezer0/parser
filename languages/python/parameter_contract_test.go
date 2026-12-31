package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonMixedParameterShapeChecksArity checks default and variadic parameter slots.
func TestPythonMixedParameterShapeChecksArity(t *testing.T) {
	const source = "class Service:\n    def handle(self, user: User, mode: Mode = None, *args, **kwargs) -> Result:\n        return Result()\n"
	result, err := NewPythonExtractor().Extract("parameters.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"user": 1, "mode": 2, "*args": 3, "**kwargs": 4}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "handle" {
			if node.ArgCount == nil || node.ArgCount.String() != "1..*" {
				t.Errorf("method arity=%v", node.ArgCount)
			}
		}
		if node.Kind != basetypes.KindParam {
			continue
		}
		if slot, ok := want[node.Name]; ok {
			if node.Meta[basetypes.MetaPosition] != slot {
				t.Errorf("param %s slot=%v, want %d", node.Name, node.Meta[basetypes.MetaPosition], slot)
			}
			delete(want, node.Name)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing params %v", want)
	}
}

// TestPythonMultilineParameterUsesPublishedDeclaration verifies the value-flow source and signature agree.
func TestPythonMultilineParameterUsesPublishedDeclaration(t *testing.T) {
	const source = "class Service:\n    def handle(\n        self,\n        item,\n    ):\n        local = item\n        return local\n"
	result, err := NewPythonExtractor().Extract("multiline.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var parameter *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "item" {
			parameter = node
			break
		}
	}
	if parameter == nil || parameter.StartLine != 4 {
		t.Fatalf("parameter declaration = %+v, want line 4", parameter)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == parameter.ID && result.EdgeTargetIdentity(edge).Name == "local" {
			return
		}
	}
	t.Fatal("local binding did not use the published parameter ID")
}
