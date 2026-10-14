package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpTupleSignatureKeepsComponentTypes checks tuple parameter and return evidence.
func TestCSharpTupleSignatureKeepsComponentTypes(t *testing.T) {
	const source = `class Pairing {
    (int, string) Echo((int, string) pair) { return pair; }
}`
	result, err := NewCSharpExtractor().Extract("Pairing.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, param := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Echo" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam && node.Name == "pair" {
			param = node.ID
		}
	}
	if owner == "" || param == "" {
		t.Fatalf("missing method=%q parameter=%q", owner, param)
	}
	components := map[string]map[string]bool{owner: {}, param: {}}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReferences || edge.Meta[basetypes.MetaRefContext] != basetypes.RefContextType || (edge.From != owner && edge.From != param) {
			continue
		}
		components[edge.From][basetypes.ToNodeFromID(edge.To).Name] = true
	}
	for _, from := range []string{owner, param} {
		if !components[from]["int"] || !components[from]["string"] {
			t.Fatalf("tuple component references for %s = %v", from, components[from])
		}
	}
}
