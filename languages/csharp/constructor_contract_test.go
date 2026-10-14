package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpConstructorHasMethodAndOwner checks constructor graph identity.
func TestCSharpConstructorHasMethodAndOwner(t *testing.T) {
	const source = `class Widget { public Widget(int size) { } }`
	result, err := NewCSharpExtractor().Extract("Widget.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var owner, constructor string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Widget" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "Widget" && node.Meta[basetypes.MetaIsConstructor] == true {
			constructor = node.ID
		}
	}
	if owner == "" || constructor == "" {
		t.Fatalf("owner=%q constructor=%q", owner, constructor)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.From == constructor && edge.To == owner {
			return
		}
	}
	t.Fatal("constructor missing member_of owner")
}
