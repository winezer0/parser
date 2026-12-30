package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
)

// TestJavaObservedBufferContracts keeps the observed mutable type distinct from StringBuilder.
func TestJavaObservedBufferContracts(t *testing.T) {
	for _, tc := range []struct {
		name, model string
		arity       int
		returns     []string
	}{
		{"append", "java.stringbuffer.append", 1, []string{"StringBuffer"}},
		{"setLength", "java.stringbuffer.setlength", 1, nil},
		{"toString", "java.stringbuffer.tostring", 0, []string{"String"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			method, found := LookupReceiverMethod("java", "java.lang", "StringBuffer", tc.name)
			require.True(t, found)
			for count := 0; count <= 3; count++ {
				selected, matched := MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(count))})
				require.Equal(t, count == tc.arity, matched)
				if !matched {
					continue
				}
				require.Equal(t, tc.returns, selected.ReturnTypes)
				require.NotNil(t, selected.ContentModel)
				require.Equal(t, tc.model, selected.ContentModel.ID)
				if tc.name == "setLength" {
					require.Empty(t, selected.ContentModel.CompleteReturns)
					require.Equal(t, []basetypes.ContentEffect{{From: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver}, To: basetypes.ContentPort{Kind: basetypes.ContentPortReceiver, Field: "$content"}, Extent: basetypes.ContentExtentPartial}}, selected.ContentModel.Effects)
				}
			}
			_, found = LookupReceiverMethod("java", "vendor", "StringBuffer", tc.name)
			require.False(t, found)
		})
	}
}
