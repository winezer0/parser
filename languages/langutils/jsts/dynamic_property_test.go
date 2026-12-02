package jsts_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

// TestDynamicPropertyKeysUseActualSyntax keeps JS and TS expression classification identical.
func TestDynamicPropertyKeysUseActualSyntax(t *testing.T) {
	for _, language := range []struct {
		name      string
		extension string
		extractor basetypes.Extractor
	}{
		{"javascript", ".js", javascript.NewJavaScriptExtractor()}, {"jsx", ".jsx", javascript.NewJavaScriptExtractor()},
		{"typescript", ".ts", typescript.NewTypeScriptExtractor()}, {"tsx", ".tsx", typescript.NewTypeScriptExtractor()},
	} {
		if closer, ok := language.extractor.(interface{ Close() error }); ok {
			t.Cleanup(func() { require.NoError(t, closer.Close()) })
		}
		for _, test := range []struct {
			expression, key string
			kind            basetypes.DynamicKeyKind
		}{
			{`'run'`, "run", basetypes.DynamicKeyLiteral},
			{`" run "`, " run ", basetypes.DynamicKeyLiteral},
			{`key`, "key", basetypes.DynamicKeyUnknown},
			{`'ru' + 'n'`, "'ru' + 'n'", basetypes.DynamicKeyUnknown},
			{"`run`", "`run`", basetypes.DynamicKeyUnknown},
			{`'r\u0075n'`, `'r\u0075n'`, basetypes.DynamicKeyUnknown},
		} {
			t.Run(language.name+"/"+test.expression, func(t *testing.T) {
				source := []byte("function invoke(table, key) { table[" + test.expression + "](); }")
				result, err := language.extractor.Extract("keys"+language.extension, source, nil)
				require.NoError(t, err)
				t.Cleanup(result.Tree.Release)
				var facts []basetypes.DynamicCallFact
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeCalls {
						facts = append(facts, dynamicdispatch.FactFromEdge(edge))
					}
				}
				require.Len(t, facts, 1)
				require.Equal(t, test.key, facts[0].Key)
				require.Equal(t, test.kind, facts[0].KeyKind)
			})
		}
	}
	key, kind := jsts.DynamicPropertyKey(nil, nil)
	require.Empty(t, key)
	require.Equal(t, basetypes.DynamicKeyUnknown, kind)
}
