package syntax

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/tsitter"
)

// TestDeclarationShapes preserves return dimensions and formal/variadic parameter syntax.
func TestDeclarationShapes(t *testing.T) {
	root, src := parseSyntax(t, `class Child extends pkg.Parent<String> {
 String[] method(String first[], java.util.List<String>... rest)[] { return null; }
}`)
	require.Equal(t, "pkg.Parent", ParentClass(findSyntax(root, "class_declaration"), src))
	method := findSyntax(root, "method_declaration")
	require.Equal(t, "String[][]", ReturnTypeRaw(method, src))
	parameters := FormalParameters(method)
	require.NotNil(t, parameters)
	var got []string
	for i := 0; i < int(parameters.NamedChildCount()); i++ {
		parameter := parameters.NamedChild(i)
		got = append(got, ParameterName(parameter, src)+":"+ParameterDeclaredType(parameter, src))
	}
	require.Equal(t, []string{"first:String[]", "rest:java.util.List<String>"}, got)
	require.Empty(t, ParentClass(nil, src))
	require.Empty(t, ParameterDeclaredType(nil, src))
	require.Empty(t, ParameterName(nil, src))
	require.Empty(t, ReturnTypeRaw(root, src))
}

// TestAnnotationSyntax checks raw arguments, source order and public line coordinates.
func TestAnnotationSyntax(t *testing.T) {
	root, src := parseSyntax(t, "@Entity\n@Table(name = \"users\")\npublic class User {}")
	require.Equal(t, []Annotation{{Name: "Entity", Line: 1}, {Name: "Table", Args: `name = "users"`, Line: 2}}, Annotations(findSyntax(root, "class_declaration"), src))
	require.Nil(t, Annotations(nil, src))
	require.Nil(t, Annotations(root, src))
	_, ok := readAnnotation(nil, src)
	require.False(t, ok)
}

// TestTraversalPruning keeps source-order traversal and caller-selected boundaries stable.
func TestTraversalPruning(t *testing.T) {
	root, src := parseSyntax(t, `class Outer { void first() {} class Inner { Inner() {} void second() {} } }`)
	var all []string
	Walk(root, func(node *tsitter.Node) bool {
		if IsFunctionDeclaration(node) {
			all = append(all, IdentifierName(node, src))
		}
		return true
	})
	require.Equal(t, []string{"first", "Inner", "second"}, all)
	var pruned []string
	Walk(root, func(node *tsitter.Node) bool {
		if node.Type() == "class_declaration" && IdentifierName(node, src) == "Inner" {
			return false
		}
		if IsFunctionDeclaration(node) {
			pruned = append(pruned, IdentifierName(node, src))
		}
		return true
	})
	require.Equal(t, []string{"first"}, pruned)
	Walk(nil, func(*tsitter.Node) bool { t.Fatal("nil traversal callback"); return true })
	require.False(t, IsFunctionDeclaration(nil))
}
