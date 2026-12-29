package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
)

// TestJavaObservedBuilderContracts pins exact overloads and content-only mutation semantics.
func TestJavaObservedBuilderContracts(t *testing.T) {
	for _, name := range []string{"indexOf", "deleteCharAt"} {
		t.Run(name, func(t *testing.T) {
			method, ok := LookupReceiverMethod("java", "java.lang", "StringBuilder", name)
			require.True(t, ok)
			for count := 0; count <= 3; count++ {
				selected, found := MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(count))})
				require.Equal(t, count == 1 || name == "indexOf" && count == 2, found)
				if !found {
					continue
				}
				require.Equal(t, "1.5", selected.Availability.Since)
				require.NotNil(t, selected.ContentModel)
				if name == "indexOf" {
					require.Equal(t, []string{"int"}, selected.ReturnTypes)
					require.Empty(t, selected.ContentModel.CompleteReturns)
					require.Equal(t, "java.stringbuilder.indexof", selected.ContentModel.ID)
				} else {
					require.Equal(t, []string{"StringBuilder"}, selected.ReturnTypes)
					require.Equal(t, []int{0}, selected.ContentModel.CompleteReturns)
					require.Equal(t, "java.stringbuilder.deletecharat", selected.ContentModel.ID)
					require.Len(t, selected.ContentModel.Effects, 2)
					require.Equal(t, basetypes.ContentPortReceiver, selected.ContentModel.Effects[0].From.Kind)
					require.Equal(t, basetypes.ContentPortReceiver, selected.ContentModel.Effects[0].To.Kind)
					require.Equal(t, basetypes.ContentExtentPartial, selected.ContentModel.Effects[0].Extent)
				}
			}
			_, ok = LookupReceiverMethod("java", "vendor", "StringBuilder", name)
			require.False(t, ok)
		})
	}
}
