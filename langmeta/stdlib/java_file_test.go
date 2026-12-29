package stdlib

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
)

// TestJavaObservedFileContracts pins exact signatures without claiming complete or sanitized path contents.
func TestJavaObservedFileContracts(t *testing.T) {
	for _, tc := range []struct{ name, result, since string }{
		{"getAbsoluteFile", "java.io.File", "1.2"}, {"toPath", "java.nio.file.Path", "1.7"}, {"toString", "java.lang.String", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			method, ok := LookupReceiverMethod("java", "java.io", "File", tc.name)
			require.True(t, ok)
			require.Equal(t, []string{tc.result}, method.ReturnTypes)
			require.Equal(t, tc.since, method.Availability.Since)
			for _, count := range []int{0, 1, 2} {
				selected, found := MatchMethod(method, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(count))})
				require.Equal(t, count == 0, found)
				if !found {
					continue
				}
				require.NotNil(t, selected.ContentModel)
				require.Empty(t, selected.ContentModel.CompleteReturns)
				require.Len(t, selected.ContentModel.Effects, 1)
				require.Equal(t, basetypes.ContentPortReceiver, selected.ContentModel.Effects[0].From.Kind)
				require.Equal(t, basetypes.ContentPortReturn, selected.ContentModel.Effects[0].To.Kind)
				require.Zero(t, selected.ContentModel.Effects[0].To.Position)
			}
			_, ok = LookupReceiverMethod("java", "vendor.io", "File", tc.name)
			require.False(t, ok)
		})
	}
}
