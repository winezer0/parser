package declarations_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestConstructorSignature preserves constructor identity, generic parameters and throws.
func TestConstructorSignature(t *testing.T) {
	result, err := java.NewJavaExtractor().Extract("Owner.java", []byte(`class Owner {
 @Inject public <T extends Number> Owner(T value) throws Failure {}
}`), nil)
	require.NoError(t, err)
	var constructor, parameter *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Owner" {
			constructor = node
		}
		if node.Kind == basetypes.KindParam && node.Name == "value" {
			parameter = node
		}
	}
	require.NotNil(t, constructor)
	require.NotNil(t, parameter)
	require.Equal(t, true, constructor.Meta[basetypes.MetaIsConstructor])
	require.Equal(t, "Owner", constructor.TypeName)
	require.Equal(t, 2, constructor.StartLine)
	require.Equal(t, 1, parameter.Meta[basetypes.MetaPosition])
	var throws, paramOf, annotation bool
	for _, edge := range result.Edges {
		if edge.From == constructor.ID && edge.Kind == basetypes.EdgeThrows {
			require.Equal(t, (basetypes.ToNode{NodeKind: basetypes.KindType, Name: "Failure", Language: basetypes.LanguageJava}).ToNodeID(), edge.To)
			throws = true
		}
		if edge.From == parameter.ID && edge.Kind == basetypes.EdgeParamOf {
			require.Equal(t, constructor.ID, edge.To)
			paramOf = true
		}
		if edge.From == constructor.ID && edge.Kind == basetypes.EdgeAnnotated {
			annotation = true
		}
	}
	require.True(t, throws)
	require.True(t, paramOf)
	require.True(t, annotation)
}

// TestMethodProviderAndDocumentedConstant preserves declaration metadata across the handoff.
func TestMethodProviderAndDocumentedConstant(t *testing.T) {
	result, err := java.NewJavaExtractor().Extract("Factory.java", []byte(`class Factory {
 /** Constant documentation. */ public static final String LABEL = "ready";
 /** Provider documentation. */ @Bean public <T> Result provide() { return null; }
}`), nil)
	require.NoError(t, err)
	var method, constant *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "provide" {
			method = node
		}
		if node.Kind == basetypes.KindConstant && node.Name == "LABEL" {
			constant = node
		}
	}
	require.NotNil(t, method)
	require.NotNil(t, constant)
	require.Equal(t, "/** Provider documentation. */", method.Meta[basetypes.MetaDoc])
	require.Equal(t, "/** Constant documentation. */", constant.Meta[basetypes.MetaDoc])
	require.Equal(t, "ready", constant.Meta[basetypes.MetaValue])
	found := false
	for _, edge := range result.Edges {
		if edge.From == method.ID && edge.Kind == basetypes.EdgeProvides {
			require.Equal(t, (basetypes.ToNode{NodeKind: basetypes.KindType, Name: "Result", Language: basetypes.LanguageJava}).ToNodeID(), edge.To)
			require.Equal(t, "bean", edge.Meta[basetypes.MetaBinding])
			found = true
		}
	}
	require.True(t, found)
}
