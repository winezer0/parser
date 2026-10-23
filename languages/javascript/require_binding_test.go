package javascript

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestRequireBindingAuthority rejects CommonJS import facts when require denotes a local value.
func TestRequireBindingAuthority(t *testing.T) {
	for _, tc := range []struct {
		source  string
		imports int
	}{
		{"const api=require('./library'); api.run();", 1},
		{"function f(require){const api=require('./library'); api.run();}", 0},
		{"function f(){const api=require('./library'); let require; api.run();}", 0},
		{"import require from './factory'; const api=require('./library'); api.run();", 1},
		{"with(scope){const api=require('./library'); api.run();}", 0},
		{"require=factory; const api=require('./library'); api.run();", 0},
		{"globalThis.require=factory; const api=require('./library'); api.run();", 0},
		{"const api=require('./library'); require=factory; api.run();", 1},
	} {
		result, err := NewJavaScriptExtractor().Extract("require-binding.js", []byte(tc.source), nil)
		require.NoError(t, err)
		require.Len(t, result.ImportBindingFacts, tc.imports)
		if tc.imports != 0 {
			continue
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls {
				require.Nil(t, edge.Meta[basetypes.MetaImportPath])
			}
		}
	}
}
