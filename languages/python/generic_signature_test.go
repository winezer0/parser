package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonPEP695GenericParameterKeepsMemberAndTypeEvidence checks function generics.
func TestPythonPEP695GenericParameterKeepsMemberAndTypeEvidence(t *testing.T) {
	const source = "def identity[T](value: T) -> T:\n    return value\n"
	result, err := NewPythonExtractor().Extract("generic_identity.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var functionID, genericID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "identity" {
			functionID = node.ID
		}
		if node.Kind == basetypes.KindGenericParam && node.Name == "T" {
			genericID = node.ID
		}
	}
	if functionID == "" || genericID == "" {
		t.Fatalf("function/generic=%q/%q", functionID, genericID)
	}
	found := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == genericID && edge.To == functionID {
			found = true
		}
	}
	if !found {
		t.Fatal("generic parameter missing member_of owner")
	}
}

// TestPythonPEP695BoundedGenericPreservesConstraint checks named bounds.
func TestPythonPEP695BoundedGenericPreservesConstraint(t *testing.T) {
	const source = "class Base:\n    pass\ndef convert[T: Base, U](value: T) -> U:\n    return value\n"
	result, err := NewPythonExtractor().Extract("bounded_generic.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	params := map[string]any{}
	ids := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindGenericParam {
			params[node.Name] = node.Meta[basetypes.MetaBound]
			ids[node.Name] = node.ID
		}
	}
	if len(params) != 2 || params["T"] != "Base" || params["U"] != nil {
		t.Errorf("generic params=%v", params)
	}
	boundEdges := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeTypedAs {
			continue
		}
		if edge.From == ids["T"] {
			if basetypes.ToNodeFromID(edge.To).Name != "Base" {
				t.Errorf("bound target=%s", edge.To)
			}
			boundEdges++
		}
		if edge.From == ids["U"] {
			t.Errorf("unbounded U has type edge: %+v", edge)
		}
	}
	if boundEdges != 1 {
		t.Errorf("bound edges=%d, want 1", boundEdges)
	}
}
