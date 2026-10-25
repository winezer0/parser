package csharp

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpNestedAndExtensionEvidence preserves declaration facts without selecting cross-file targets.
func TestCSharpNestedAndExtensionEvidence(t *testing.T) {
	source := `namespace Demo { public static partial class Outer {
 public static string Describe(this string value, int width = 0) { return value; }
 private class Inner { void Run() {} }
} }`
	result, err := NewCSharpExtractor().Extract("members.cs", []byte(source), nil)
	require.NoError(t, err)
	defer result.Tree.Close()
	nodes := make(map[string]*basetypes.Node)
	for _, node := range result.Nodes {
		nodes[node.Name] = node
	}
	require.Equal(t, "string", nodes["Describe"].Meta[basetypes.MetaCSharpExtensionReceiver])
	require.Equal(t, 1, nodes["Describe"].ArgCount.Min)
	require.Equal(t, 2, *nodes["Describe"].ArgCount.Max)
	require.Equal(t, true, nodes["Outer"].Meta[basetypes.MetaCSharpPartialType])
	require.NotContains(t, nodes["Inner"].Meta, basetypes.MetaCSharpPartialType)
	found := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeDefines && edge.From == nodes["Outer"].ID && edge.To == nodes["Inner"].ID {
			found = true
		}
	}
	require.True(t, found, "nested ownership must be explicit")
}

// TestCSharpOrdinaryMethodsHaveNoExtensionReceiver rejects parameter names and body text as modifiers.
func TestCSharpOrdinaryMethodsHaveNoExtensionReceiver(t *testing.T) {
	for _, source := range []string{
		`class Service { public static void Run(string value) {} }`,
		`class Service { public void Run(string value) { var text = "this string"; } }`,
	} {
		result, err := NewCSharpExtractor().Extract("ordinary.cs", []byte(source), nil)
		require.NoError(t, err)
		for _, node := range result.Nodes {
			require.NotContains(t, node.Meta, basetypes.MetaCSharpExtensionReceiver)
		}
		result.Tree.Close()
	}
}

// TestCSharpExtensionReceiverWhitespace uses token boundaries rather than a literal space.
func TestCSharpExtensionReceiverWhitespace(t *testing.T) {
	for _, separator := range []string{" ", "\t", "\n"} {
		result, err := NewCSharpExtractor().Extract("extensions.cs", []byte("static class Extensions { static string Describe(this"+separator+"string value) { return value; } }"), nil)
		require.NoError(t, err)
		found := false
		for _, node := range result.Nodes {
			if node.Name == "Describe" {
				require.Equal(t, "string", node.Meta[basetypes.MetaCSharpExtensionReceiver])
				found = true
			}
		}
		require.True(t, found)
		result.Tree.Close()
	}
}
