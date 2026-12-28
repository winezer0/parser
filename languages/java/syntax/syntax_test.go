package syntax

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/java"
)

// parseSyntax uses the production grammar while retaining the tree for the test lifetime.
func parseSyntax(t *testing.T, source string) (*tsitter.Node, []byte) {
	t.Helper()
	p := tsitter.NewParser()
	t.Cleanup(p.Close)
	require.NoError(t, p.SetLanguage(java.GetLanguage()))
	src := []byte(source)
	tree, err := p.ParseCtx(t.Context(), nil, src)
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	require.False(t, tree.RootNode().HasError(), "%s", tree.RootNode().String())
	return tree.RootNode(), src
}

// findSyntax returns the first node of a grammar kind from a small inline declaration.
func findSyntax(node *tsitter.Node, kind string) *tsitter.Node {
	if node.Type() == kind {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if found := findSyntax(node.NamedChild(i), kind); found != nil {
			return found
		}
	}
	return nil
}

// TestTypeNames keeps the existing normalization rules stable through extraction.
func TestTypeNames(t *testing.T) {
	for _, tc := range []struct{ raw, normalized, canonical string }{
		{"", "", ""}, {" int ", "", "int"}, {"String", "String", "String"},
		{"var", "", "var"}, {"lowercase", "", "lowercase"},
		{" Widget[] ", "Widget", "Widget"}, {"Box<Item>", "Box", "Box"},
		{"java.util.List<Item>", "", "List"},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			require.Equal(t, tc.normalized, NormalizeTypeName(tc.raw))
			require.Equal(t, tc.canonical, CanonicalTypeRef(tc.raw))
		})
	}
}

// TestConstructedTypes distinguishes direct construction, wrappers, and ordinary expressions.
func TestConstructedTypes(t *testing.T) {
	for _, tc := range []struct{ expression, want string }{
		{"new Widget()", "Widget"}, {"(new Box<Item>())", "Box"}, {"value", ""},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			root, src := parseSyntax(t, "class C { Object f() { return "+tc.expression+"; } }")
			expression := findSyntax(root, "return_statement").NamedChild(0)
			require.Equal(t, tc.want, ConstructedReceiverType(expression, src))
			if construction := findSyntax(root, "object_creation_expression"); construction != nil {
				require.Equal(t, tc.want, ConstructedType(construction, src))
			}
		})
	}
	require.Empty(t, ConstructedType(nil, nil))
	require.Empty(t, ConstructedReceiverType(nil, nil))
	root, src := parseSyntax(t, "class C {}")
	require.Empty(t, ConstructedType(root, src))
}

// TestDeclarationReaders checks names, visibility, documentation, containers, and annotations.
func TestDeclarationReaders(t *testing.T) {
	for _, visibility := range []string{"", "public", "private", "protected"} {
		t.Run(visibility, func(t *testing.T) {
			root, src := parseSyntax(t, "class C { /** method doc */\n @Deprecated @SuppressWarnings(\"unchecked\") "+visibility+" static void f() {} }")
			method := findSyntax(root, "method_declaration")
			require.NotNil(t, method)
			require.Equal(t, "f", IdentifierName(method, src))
			want := visibility
			if want == "" {
				want = "package"
			}
			require.Equal(t, want, Visibility(method, src))
			require.Equal(t, "/** method doc */", Documentation(method, src))
			require.True(t, MethodIsStatic(method, src))
			require.True(t, MethodHasAnnotation(method, src, "Deprecated"))
			require.True(t, MethodHasAnnotation(method, src, "SuppressWarnings"))
			require.False(t, MethodHasAnnotation(method, src, "Missing"))
			require.Equal(t, "C", IdentifierName(EnclosingContainer(method, "class_declaration"), src))
			require.Equal(t, "C", IdentifierName(EnclosingContainerAny(method, "interface_declaration", "class_declaration"), src))
			require.Nil(t, EnclosingContainer(method, "interface_declaration"))
			require.Nil(t, EnclosingContainerAny(method, "interface_declaration"))
		})
	}
	root, src := parseSyntax(t, "class C { void f() {} }")
	method := findSyntax(root, "method_declaration")
	require.False(t, MethodIsStatic(method, src))
	require.False(t, MethodHasAnnotation(method, src, "Missing"))
	require.Empty(t, Documentation(method, src))
	require.Empty(t, Documentation(root, src))
	require.Empty(t, IdentifierName(root, src))
	require.Empty(t, IdentifierName(nil, src))
	require.Empty(t, Documentation(nil, src))
	require.Equal(t, "package", Visibility(nil, src))
	require.Nil(t, EnclosingContainer(nil, "class_declaration"))
	require.Nil(t, EnclosingContainerAny(nil, "class_declaration"))
	require.False(t, MethodIsStatic(nil, src))
}

// TestFieldConstants verifies modifier and literal extraction with nonconstant neighbors.
func TestFieldConstants(t *testing.T) {
	for _, tc := range []struct {
		declaration, value string
		constant, literal  bool
	}{
		{`static final String VALUE = "text";`, "text", true, true},
		{`static final int VALUE = 2;`, "", true, false},
		{`static final String VALUE;`, "", true, false},
		{`final String VALUE = "text";`, "", false, false},
		{`String VALUE = "text";`, "", false, false},
	} {
		t.Run(tc.declaration, func(t *testing.T) {
			root, src := parseSyntax(t, "class C { "+tc.declaration+" }")
			field := findSyntax(root, "field_declaration")
			require.Equal(t, tc.constant, IsStaticFinal(field, src))
			value, ok := StaticFinalStringValue(field, src)
			require.Equal(t, tc.value, value)
			require.Equal(t, tc.literal, ok)
			if literal := findSyntax(root, "string_literal"); literal != nil {
				require.Equal(t, "text", StringLiteralText(literal, src))
			}
		})
	}
	require.False(t, IsStaticFinal(nil, nil))
	value, ok := StaticFinalStringValue(nil, nil)
	require.Empty(t, value)
	require.False(t, ok)
	require.Empty(t, StringLiteralText(nil, nil))
	root, src := parseSyntax(t, "class C {}")
	require.Equal(t, "class C {}", StringLiteralText(root, src))
}

// TestImportSpellings retains the current explicit import map without introducing target resolution.
func TestImportSpellings(t *testing.T) {
	root, src := parseSyntax(t, "import java.util.List; import static java.util.Collections.emptyList; class C {}")
	require.Equal(t, map[string]string{"List": "java.util.List", "emptyList": "java.util.Collections.emptyList"}, ImportMap(root, src))
}
