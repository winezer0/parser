package typescript

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestTSLexicalQueryBoundaries keeps missing syntax and import evidence conservative.
func TestTSLexicalQueryBoundaries(t *testing.T) {
	require.Nil(t, tsLexicalQuery(nil, nil, nil))
	require.Nil(t, tsLexicalQuery(nil, nil, []basetypes.LexicalQuery{nil}))
	require.False(t, tsImportVisibleAtCall(nil, "process", nil))
	typ, occupied := tsVisibleCallBindingType(nil, "value", nil)
	require.Empty(t, typ)
	require.True(t, occupied)
	binding, exists := tsImportBindingFor(nil, "value")
	require.False(t, exists)
	require.Empty(t, binding)
	require.Empty(t, boundedTSExpression(nil, nil))
}

// TestTSErasedImportDoesNotReplaceRuntimeGlobal separates type imports from implicit runtime names.
func TestTSErasedImportDoesNotReplaceRuntimeGlobal(t *testing.T) {
	source := []byte("import type {parseInt, Date, process} from 'types-only';\nfunction f(){parseInt('1'); new Date(); process.nextTick(); process.env.KEY;}\n")
	result, err := NewTypeScriptExtractor().Extract("erased-import.ts", source, nil)
	require.NoError(t, err)
	calls := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 2 {
			continue
		}
		calls++
		require.Nil(t, edge.Meta[basetypes.MetaImportPath])
		require.Nil(t, edge.Meta[basetypes.MetaImportShadowed])
	}
	require.Equal(t, 3, calls)
}
