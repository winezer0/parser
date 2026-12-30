package builtin

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonConversionDependencies retains content without promising custom codec behavior.
func TestPythonConversionDependencies(t *testing.T) {
	for _, tc := range []struct{ name, result, model string }{
		{"str.encode", "bytes", "python.str.encode"},
		{"bytes.decode", "str", "python.bytes.decode"},
		{"bytearray.decode", "str", "python.bytearray.decode"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, found := LookupCallable("python", tc.name, basetypes.KindMethod)
			require.True(t, found)
			require.Equal(t, []string{tc.result}, value.ReturnTypes)
			require.NotNil(t, value.ContentModel)
			require.Equal(t, tc.model, value.ContentModel.ID)
			require.Empty(t, value.ContentModel.CompleteReturns)
			require.Equal(t, []basetypes.ContentEffect{
				{From: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn}},
				{From: basetypes.ContentPort{Kind: basetypes.ContentPortArgument, AllArguments: true}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn}},
			}, value.ContentModel.Effects)
		})
	}
}
