package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
)

// TestJavaFormatContracts retains both exact declarations and only conservative content dependencies.
func TestJavaFormatContracts(t *testing.T) {
	method, ok := LookupReceiverMethod("java", "java.lang", "String", "format")
	require.True(t, ok)
	require.Len(t, method.Signatures, 2)
	for i, parameters := range [][]string{{"String", "Object[]"}, {"java.util.Locale", "String", "Object[]"}} {
		signature := method.Signatures[i]
		require.Equal(t, parameters, signature.ParamTypes)
		require.Equal(t, i+1, signature.ArgCount.Min)
		require.Nil(t, signature.ArgCount.Max)
		require.Equal(t, "1.5", signature.Availability.Since)
	}
	for _, tc := range []struct {
		name string
		call callshape.Call
		want bool
	}{
		{"missing_format", callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(0))}, false},
		{"format_only", callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(1)), ArgumentTypes: []string{"java.lang.String"}}, true},
		{"ordinary", callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(2)), ArgumentTypes: []string{"java.lang.String", "char"}}, true},
		{"locale", callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(3)), ArgumentTypes: []string{"java.util.Locale", "java.lang.String", "java.lang.Object"}}, true},
		{"packed_array", callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(2)), ArgumentTypes: []string{"java.lang.String", "Object[]"}}, true},
		{"unknown_length", callshape.Call{Arity: &basetypes.ArityRange{Min: 1}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected, matched := MatchMethod(method, tc.call)
			require.Equal(t, tc.want, matched)
			if !matched {
				return
			}
			require.Equal(t, []string{"String"}, selected.ReturnTypes)
			require.NotNil(t, selected.ContentModel)
			require.Equal(t, "java.string.format", selected.ContentModel.ID)
			require.Empty(t, selected.ContentModel.CompleteReturns)
			require.Empty(t, selected.ContentModel.DefaultReturnState)
			require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortArgument, AllArguments: true}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReturn}}}, selected.ContentModel.Effects)
		})
	}
	_, ok = LookupReceiverMethod("java", "vendor", "String", "format")
	require.False(t, ok)
}
