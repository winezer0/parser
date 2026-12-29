package stdlib

import (
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"testing"
)

// TestSystemCatalogCoverage checks representative native identities for all supported language catalogs.
// Existing builtins retain ownership; coverage does not require redundant standard-library entries.
func TestSystemCatalogCoverage(t *testing.T) {
	for _, tc := range []struct {
		language, pkg, receiver, name string
		arity                         int
	}{
		{"go", "strings", "", "TrimSpace", 1}, {"java", "java.util", "List", "get", 1},
		{"python", "json", "", "loads", 1}, {"rust", "alloc::vec", "Vec", "len", 0},
		{"c", "string.h", "", "strlen", 1}, {"cpp", "string", "string", "size", 0},
		{"csharp", "System", "string", "Trim", 0}, {"kotlin", "kotlin.text", "String", "substring", 1},
		{"ruby", "String", "String", "strip", 0}, {"dart", "dart:core", "String", "trim", 0},
		{"fsharp", "System.IO", "File", "ReadAllText", 1}, {"scala", "scala.collection.immutable", "List", "size", 0},
		{"swift", "Swift", "String", "lowercased", 0},
	} {
		t.Run(tc.language, func(t *testing.T) {
			var arity *basetypes.ArityRange
			if tc.receiver != "" {
				value, ok := LookupReceiverMethod(tc.language, tc.pkg, tc.receiver, tc.name)
				require.True(t, ok)
				arity = value.ArgCount
			} else {
				value, ok := LookupFunction(tc.language, tc.pkg, tc.name)
				require.True(t, ok)
				arity = value.ArgCount
			}
			require.NotNil(t, arity)
			require.True(t, arity.Contains(tc.arity))
			require.False(t, LookupCallable(tc.language, tc.pkg, tc.receiver, "__missing_system_callable__"))
		})
	}
	for _, language := range []string{"javascript", "typescript"} {
		require.True(t, builtin.LookupKind(language, "JSON.parse", basetypes.KindMethod))
	}
	require.True(t, builtin.LookupKind("php", "json_decode", basetypes.KindFunction))
}
