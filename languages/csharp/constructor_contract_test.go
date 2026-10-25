package csharp

import (
	"testing"

	"github.com/stretchr/testify/require"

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

// TestConstructorCallsRetainExactOwners checks same-line overloads and static constructor bodies.
func TestConstructorCallsRetainExactOwners(t *testing.T) {
	const source = `class Widget {
    public Widget() { Touch(); } public Widget(int size) { Touch(); }
    static Widget() { Touch(); }
    static void Touch() { }
}`
	result, err := NewCSharpExtractor().Extract("Widget.cs", []byte(source), nil)
	require.NoError(t, err)
	var constructors []*basetypes.Node
	var target *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Touch" {
			target = node
		}
		if node.Kind == basetypes.KindMethod && node.Meta[basetypes.MetaIsConstructor] == true {
			constructors = append(constructors, node)
		}
	}
	require.NotNil(t, target)
	require.Len(t, constructors, 3)
	for _, constructor := range constructors {
		var actual []string
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls && edge.From == constructor.ID {
				actual = append(actual, edge.To)
			}
		}
		require.Equal(t, []string{target.ID}, actual, "constructor %s", constructor.ID)
	}
}
