package golang

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestGoGroupedCallableArity checks function and method extraction through the shared counter.
func TestGoGroupedCallableArity(t *testing.T) {
	for _, declaration := range []string{
		"func f(a, b string) {}",
		"func (item Item) f(a, b string) {}",
	} {
		t.Run(declaration, func(t *testing.T) {
			result, err := NewGoExtractor().Extract("arity.go", []byte("package sample\ntype Item struct{}\n"+declaration), nil)
			require.NoError(t, err)
			var found []*basetypes.Node
			for _, node := range result.Nodes {
				if node.Name == "f" && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) {
					found = append(found, node)
				}
			}
			require.Len(t, found, 1)
			require.NotNil(t, found[0].ArgCount)
			require.Equal(t, "2", found[0].ArgCount.String())
		})
	}
}
