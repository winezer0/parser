package declarations

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/kotlin/syntax"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/kotlin"
)

// parseDeclaration retains an isolated grammar tree until the test completes.
func parseDeclaration(t *testing.T, source string) *tsitter.Node {
	t.Helper()
	p := tsitter.NewParser()
	t.Cleanup(p.Close)
	require.NoError(t, p.SetLanguage(grammar.GetLanguage()))
	tree, err := p.ParseCtx(t.Context(), nil, []byte(source))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	require.False(t, tree.RootNode().HasError(), "%s", tree.RootNode().String())
	return tree.RootNode()
}

// TestPropertyDeclarations checks explicit types, literal values and missing syntax.
func TestPropertyDeclarations(t *testing.T) {
	require.False(t, IsConst(nil, nil))
	require.Empty(t, PropertyType(nil, nil))
	require.False(t, IsMember(nil))
	v, ok := ConstLiteralValue(nil, nil)
	require.Empty(t, v)
	require.False(t, ok)
	for _, tc := range []struct {
		source, typ, value string
		constant, literal  bool
	}{
		{"const val answer: Int = 42", "Int", "42", true, true},
		{"val value = \"text\"", "", "\"text\"", false, true},
		{"val value: Double = 1.5", "Double", "1.5", false, true},
		{"val value = true", "", "true", false, true},
		{"val value = 'x'", "", "'x'", false, true},
		{"val value = factory()", "", "", false, false},
		{"val value: String by lazy { \"text\" }", "String", "", false, false},
	} {
		t.Run(tc.source, func(t *testing.T) {
			node := syntax.Child(parseDeclaration(t, tc.source), "property_declaration")
			require.NotNil(t, node)
			require.Equal(t, tc.constant, IsConst(node, []byte(tc.source)))
			require.Equal(t, tc.typ, PropertyType(node, []byte(tc.source)))
			value, literal := ConstLiteralValue(node, []byte(tc.source))
			require.Equal(t, tc.value, value)
			require.Equal(t, tc.literal, literal)
		})
	}
}

// TestVisibilityAndMemberBoundaries distinguishes nested functions from class methods.
func TestVisibilityAndMemberBoundaries(t *testing.T) {
	require.Equal(t, basetypes.VisibilityPublic, Visibility(nil, nil))
	for _, visibility := range []string{"private", "protected", "internal", "public", ""} {
		source := visibility + " fun call() {}"
		node := syntax.Child(parseDeclaration(t, source), "function_declaration")
		want := visibility
		if want == "" {
			want = basetypes.VisibilityPublic
		}
		require.Equal(t, want, Visibility(node, []byte(source)))
		require.False(t, IsMember(node))
	}
	const source = "class Box {\nfun method() { fun local() {} }\n}"
	root := parseDeclaration(t, source)
	var visit func(*tsitter.Node)
	visit = func(node *tsitter.Node) {
		if node.Type() == "function_declaration" {
			name := syntax.Child(node, "simple_identifier").Content([]byte(source))
			require.Equal(t, name == "method", IsMember(node))
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			visit(node.NamedChild(i))
		}
	}
	visit(root)
	require.False(t, IsMember(root))
}

// TestAnnotationAndRelationEmission checks public emitters against real declaration syntax.
func TestAnnotationAndRelationEmission(t *testing.T) {
	const source = "@pkg.Marker(1) @Other private class Box : pkg.Base<String>(), Runnable {}"
	root := parseDeclaration(t, source)
	node := syntax.Child(root, "class_declaration")
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: root, FilePath: "caller.kt", Language: basetypes.LanguageKotlin, Result: result})
	EmitAnnotations(nil, "owner", nil, em, map[string]bool{})
	EmitAnnotations(root, "owner", []byte(source), em, map[string]bool{})
	EmitAnnotations(node, "owner", []byte(source), em, map[string]bool{})
	require.Equal(t, []kotlinAnnotation{{"Marker", "1", 1}, {"Other", "", 1}}, kotlinCollectAnnotations(node, []byte(source)))
	EmitTypeRelations(nil, nil, "owner", em)
	EmitTypeRelations(node, []byte(source), "owner", em)
	var relations []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeExtends || edge.Kind == basetypes.EdgeImplements {
			relations = append(relations, string(edge.Kind)+":"+result.EdgeTargetIdentity(edge).Name)
		}
	}
	require.Equal(t, []string{string(basetypes.EdgeExtends) + ":Base", string(basetypes.EdgeImplements) + ":Runnable"}, relations)
	name, constructor := DelegationType(nil, nil)
	require.Empty(t, name)
	require.False(t, constructor)
	EmitEnumMembers(nil, nil, "owner", "Choice", em)
	const enumSource = "enum class Choice { FIRST, SECOND; }"
	enumRoot := parseDeclaration(t, enumSource)
	EmitEnumMembers(syntax.Child(enumRoot, "class_declaration"), []byte(enumSource), "owner", "Choice", em)
	var names []string
	for _, n := range result.Nodes {
		names = append(names, n.Name)
	}
	require.Equal(t, []string{"Marker", "Other", "FIRST", "SECOND"}, names)
}
