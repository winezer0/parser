package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/modelutils/lexical"
)

// TestCPersistedLexicalContract preserves distinct ordinary, tag and label declaration identities.
func TestCPersistedLexicalContract(t *testing.T) {
	const source = "struct same { int member; };\nint same(int input) {\n    goto same;\nsame:\n    return input;\n}\n"
	result, err := c_lang.NewCExtractor().Extract("main.c", []byte(source), nil)
	require.NoError(t, err)
	require.NotNil(t, result.LexicalIndex)
	require.True(t, result.LexicalSnapshot.Complete)
	query, ok := result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	require.True(t, ok)
	at := basetypes.LexicalPosition{Line: 5, Column: 12}
	expected := []struct {
		namespace string
		kind      string
		at        basetypes.LexicalPosition
	}{
		{"", basetypes.LexicalFunction, basetypes.LexicalPosition{Line: 2, Column: 5}},
		{basetypes.LexicalNamespaceTag, basetypes.LexicalType, basetypes.LexicalPosition{Line: 1, Column: 8}},
		{basetypes.LexicalNamespaceLabel, basetypes.LexicalLabel, basetypes.LexicalPosition{Line: 4, Column: 1}},
	}
	files := 0
	parameters := 0
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "same" {
			require.Equal(t, 2, node.StartLine)
			require.Equal(t, 5, node.StartCol)
			require.Equal(t, "2:5", node.Meta[basetypes.MetaLexicalDeclaration])
		}
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			parameters++
			require.Equal(t, 2, node.StartLine)
			require.Equal(t, 14, node.StartCol)
			require.Equal(t, "2:14", node.Meta[basetypes.MetaLexicalDeclaration])
		}
		if node.Kind != basetypes.KindFile {
			continue
		}
		files++
		decoded, err := lexical.Decode(node)
		require.NoError(t, err)
		for _, want := range expected {
			selected := query.LookupNamespace("same", want.namespace, at)
			require.Equal(t, basetypes.LexicalBound, selected.State)
			require.Equal(t, want.kind, selected.Binding.Kind)
			require.Equal(t, want.at, selected.Binding.Declaration)
			require.Equal(t, selected, decoded.LookupNamespace("same", want.namespace, at))
		}
	}
	require.Equal(t, 1, files)
	require.Equal(t, 1, parameters)
}
