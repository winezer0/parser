package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestJavaContextSignatures preserves generic declarations without needing a JDK installation.
func TestJavaContextSignatures(t *testing.T) {
	for _, tc := range []struct {
		pkg, name  string
		parameters []string
		functional string
	}{
		{"java.util", "Map", []string{"K", "V"}, ""},
		{"java.util", "Collection", []string{"E"}, ""},
		{"java.util.function", "Function", []string{"T", "R"}, "apply"},
	} {
		typ, ok := LookupType(basetypes.LanguageJava, tc.pkg, tc.name)
		require.True(t, ok)
		require.Equal(t, tc.parameters, typ.TypeParameters)
		require.Equal(t, tc.functional, typ.FunctionalMethod)
	}
	method, ok := LookupReceiverMethod(basetypes.LanguageJava, "java.util.stream", "Stream", "map")
	require.True(t, ok)
	require.Equal(t, []string{"R"}, method.TypeParameters)
	require.Equal(t, []string{"java.util.function.Function<? super T, ? extends R>"}, method.ParamTypes)
	require.Equal(t, []string{"java.util.stream.Stream<R>"}, method.ReturnTypes)
	require.True(t, method.ArgCount.Contains(1))
	require.False(t, method.ArgCount.Contains(2))
}
