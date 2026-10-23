package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/modelutils/lexical"
)

// TestPHPPersistedLexicalContract verifies source spelling and independent variable/function slots.
func TestPHPPersistedLexicalContract(t *testing.T) {
	const source = "<?php\nnamespace Demo;\nfunction RUN() { $RUN = 1; return $RUN; }\n"
	result, err := php.NewPHPExtractor().Extract("main.php", []byte(source), nil)
	require.NoError(t, err)
	require.NotNil(t, result.LexicalIndex)
	require.True(t, result.LexicalSnapshot.Complete)
	at := basetypes.LexicalPosition{Line: 3, Column: 32}
	variable := result.LexicalIndex.Lookup("$RUN", at)
	query, ok := result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	require.True(t, ok)
	function := query.LookupNamespace("run", basetypes.LexicalNamespaceFunction, at)
	require.Equal(t, basetypes.LexicalBound, variable.State)
	require.Equal(t, basetypes.LexicalPosition{Line: 3, Column: 18}, variable.Binding.Declaration)
	require.Equal(t, basetypes.LexicalBound, function.State)
	require.Equal(t, basetypes.LexicalPosition{Line: 3, Column: 10}, function.Binding.Declaration)
	files, functions := 0, 0
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			functions++
			require.Equal(t, "RUN", node.Name)
			require.Equal(t, "demo\\run", node.QualName)
			require.Equal(t, "3:10", node.Meta[basetypes.MetaLexicalDeclaration])
		}
		if node.Kind == basetypes.KindFile {
			files++
			decoded, err := lexical.Decode(node)
			require.NoError(t, err)
			require.Equal(t, variable, decoded.Lookup("$RUN", at))
			require.Equal(t, function, decoded.LookupNamespace("run", basetypes.LexicalNamespaceFunction, at))
			require.Equal(t, basetypes.LexicalAbsent, decoded.LookupNamespace("RUN", basetypes.LexicalNamespaceFunction, at).State)
		}
	}
	require.Equal(t, 1, files)
	require.Equal(t, 1, functions)
}
