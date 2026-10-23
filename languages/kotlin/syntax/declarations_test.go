package syntax

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/kotlin"
)

// parseTestSyntax retains a real grammar tree for isolated declaration assertions.
func parseTestSyntax(t *testing.T, source string) *tsitter.Node {
	t.Helper()
	p := tsitter.NewParser()
	t.Cleanup(p.Close)
	require.NoError(t, p.SetLanguage(grammar.GetLanguage()))
	tree, err := p.ParseCtx(t.Context(), nil, []byte(source))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	require.False(t, tree.RootNode().HasError(), "%s\n%s", source, tree.RootNode().String())
	return tree.RootNode()
}

// TestDirectChildAndMissingDeclarationNames checks nil, absent and direct-only grammar lookup.
func TestDirectChildAndMissingDeclarationNames(t *testing.T) {
	require.Nil(t, Child(nil, "class_declaration"))
	require.Nil(t, EnclosingType(nil))
	require.Empty(t, ContainerName(nil, nil))
	require.Empty(t, ObjectName(nil, nil))
	require.False(t, IsCompanionObject(nil, nil))
	source := "class Box {\nfun call() {}\n}\n"
	root := parseTestSyntax(t, source)
	class := Child(root, "class_declaration")
	require.NotNil(t, class)
	require.Nil(t, Child(root, "function_declaration"))
	require.Nil(t, EnclosingType(class))
	require.Equal(t, "Box", ContainerName(class, []byte(source)))
	require.Empty(t, ContainerName(root, []byte(source)))
	require.Empty(t, ObjectName(class, []byte(source)))
	require.False(t, IsCompanionObject(class, []byte(source)))
	method := Child(Child(class, "class_body"), "function_declaration")
	require.Equal(t, class.Id(), EnclosingType(method).Id())
}

// TestObjectDeclarationIdentity keeps source names distinct from companion owner names.
func TestObjectDeclarationIdentity(t *testing.T) {
	for _, tc := range []struct {
		name      string
		source    string
		kind      string
		object    string
		container string
		companion bool
	}{
		{"named object", "class Box {\nobject Item {\n}\n}\n", "object_declaration", "Item", "Item", false},
		{"named companion", "class Box {\ncompanion object Factory {\n}\n}\n", "companion_object", "Factory", "Box", true},
		{"unnamed companion", "class Box {\ncompanion object {\n}\n}\n", "companion_object", "", "Box", true},
		{"companion text is not a modifier", "class Box {\nobject Item {\nval text = \"companion object\"\n}\n}\n", "object_declaration", "Item", "Item", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := parseTestSyntax(t, tc.source)
			class := Child(root, "class_declaration")
			node := Child(Child(class, "class_body"), tc.kind)
			require.NotNil(t, node)
			require.Equal(t, tc.companion, IsCompanionObject(node, []byte(tc.source)))
			require.Equal(t, tc.object, ObjectName(node, []byte(tc.source)))
			require.Equal(t, tc.container, ContainerName(node, []byte(tc.source)))
		})
	}
}
