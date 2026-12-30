package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
)

// TestJavaObservedCharacterContracts pins the exact observed conversions without treating them as controls.
func TestJavaObservedCharacterContracts(t *testing.T) {
	for _, tc := range []struct {
		receiver, name, result, model string
		arity                         int
		parameters                    []string
		port                          string
	}{
		{"String", "toCharArray", "char[]", "java.string.tochararray", 0, nil, basetypes.ContentPortReceiver},
		{"Character", "toString", "String", "java.character.tostring_char", 1, []string{"char"}, basetypes.ContentPortArgument},
	} {
		t.Run(tc.receiver+"."+tc.name, func(t *testing.T) {
			method, ok := LookupReceiverMethod("java", "java.lang", tc.receiver, tc.name)
			require.True(t, ok)
			for count := 0; count <= 2; count++ {
				selected, matched := MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(count))})
				require.Equal(t, count == tc.arity, matched)
				if !matched {
					continue
				}
				require.Equal(t, tc.parameters, selected.ParamTypes)
				require.Equal(t, []string{tc.result}, selected.ReturnTypes)
				require.NotNil(t, selected.ContentModel)
				require.Equal(t, tc.model, selected.ContentModel.ID)
				require.Equal(t, []int{0}, selected.ContentModel.CompleteReturns)
				require.Len(t, selected.ContentModel.Effects, 1)
				require.Equal(t, tc.port, selected.ContentModel.Effects[0].From.Kind)
				require.Equal(t, basetypes.ContentPortReturn, selected.ContentModel.Effects[0].To.Kind)
			}
			_, ok = LookupReceiverMethod("java", "vendor", tc.receiver, tc.name)
			require.False(t, ok)
		})
	}
	method, ok := LookupReceiverMethod("java", "java.lang", "Character", "toString")
	require.True(t, ok)
	require.Equal(t, "1.4", method.Availability.Since)
	_, ok = MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(1)), ArgumentTypes: []string{"java.lang.String"}})
	require.True(t, ok, "the shared Java compatibility contract retains unknown conversions conservatively")
}
