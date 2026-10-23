package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/modelutils/lexical"
)

// TestCppPersistedLexicalContract keeps ordinary hiding separate from explicit type and tag lookup.
func TestCppPersistedLexicalContract(t *testing.T) {
	const source = "struct item { int member; };\nint invoke(int item) { return item; }\n"
	result, err := cpp.NewCppExtractor().Extract("main.cpp", []byte(source), nil)
	require.NoError(t, err)
	require.NotNil(t, result.LexicalIndex)
	require.True(t, result.LexicalSnapshot.Complete)
	query, ok := result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	require.True(t, ok)
	at := basetypes.LexicalPosition{Line: 2, Column: 31}
	ordinary := query.LookupNamespace("item", "", at)
	require.Equal(t, basetypes.LexicalBound, ordinary.State)
	require.Equal(t, basetypes.LexicalParameter, ordinary.Binding.Kind)
	require.Equal(t, basetypes.LexicalPosition{Line: 2, Column: 16}, ordinary.Binding.Declaration)
	files, parameters := 0, 0
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "item" {
			parameters++
			require.Equal(t, 2, node.StartLine)
			require.Equal(t, 16, node.StartCol)
			require.Equal(t, "2:16", node.Meta[basetypes.MetaLexicalDeclaration])
		}
		if node.Kind == basetypes.KindFile {
			files++
			decoded, err := lexical.Decode(node)
			require.NoError(t, err)
			require.Equal(t, ordinary, decoded.Lookup("item", at))
			for _, namespace := range []string{basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceTag} {
				typed := query.LookupNamespace("item", namespace, at)
				require.Equal(t, basetypes.LexicalBound, typed.State)
				require.Equal(t, basetypes.LexicalType, typed.Binding.Kind)
				require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: 8}, typed.Binding.Declaration)
				require.Equal(t, typed, decoded.LookupNamespace("item", namespace, at))
			}
		}
	}
	require.Equal(t, 1, files)
	require.Equal(t, 1, parameters)
}
