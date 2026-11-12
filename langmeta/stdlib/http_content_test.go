package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestHttpContentConsumers shares content effects while preserving distinct awaited carriers.
func TestHttpContentConsumers(t *testing.T) {
	for _, sample := range []struct{ name, awaited, pkg string }{
		{"ReadAsStringAsync", "String", "System"},
		{"ReadAsByteArrayAsync", "Byte[]", "System"},
		{"ReadAsStreamAsync", "Stream", "System.IO"},
	} {
		t.Run(sample.name, func(t *testing.T) {
			method, ok := LookupReceiverMethod(basetypes.LanguageCSharp, "System.Net.Http", "HttpContent", sample.name)
			require.True(t, ok)
			require.Equal(t, []string{"Task<" + sample.awaited + ">"}, method.ReturnTypes)
			require.Equal(t, sample.awaited, method.AwaitedReturnType)
			require.Equal(t, sample.pkg, method.ReturnPackage)
			require.True(t, method.ArgCount.Contains(0))
			require.False(t, method.ArgCount.Contains(1))
			require.Equal(t, []int{0}, method.ContentModel.CompleteReturns)
			require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn}}}, method.ContentModel.Effects)
			_, wrongPackage := LookupReceiverMethod(basetypes.LanguageCSharp, "Other.Http", "HttpContent", sample.name)
			require.False(t, wrongPackage)
		})
	}
}
