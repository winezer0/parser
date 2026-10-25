package cpp

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestPointerReturnDefinitions preserves pointer and reference returning function identities.
func TestPointerReturnDefinitions(t *testing.T) {
	for _, shape := range []string{"char*", "char&"} {
		t.Run(shape, func(t *testing.T) {
			source := shape + " Factory::make() { return value; } " + shape + " create() { return value; }"
			result, err := NewCppExtractor().Extract("factory.cpp", []byte(source), nil)
			require.NoError(t, err)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Close)
			}
			got := map[string]basetypes.NodeKind{}
			for _, node := range result.Nodes {
				if node.Name == "make" || node.Name == "create" {
					got[node.Name] = node.Kind
				}
			}
			require.Equal(t, map[string]basetypes.NodeKind{"make": basetypes.KindMethod, "create": basetypes.KindFunction}, got)
		})
	}
}
