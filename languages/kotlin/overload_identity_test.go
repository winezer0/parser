package kotlin

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinOverloadIdentities preserves same-line declarations of functions and methods.
func TestKotlinOverloadIdentities(t *testing.T) {
	for _, wrapper := range []struct {
		name, prefix, suffix string
		kind                 basetypes.NodeKind
	}{
		{"functions", "", "", basetypes.KindFunction},
		{"methods", "class Sample { ", " }", basetypes.KindMethod},
	} {
		t.Run(wrapper.name, func(t *testing.T) {
			source := wrapper.prefix + "fun run(a: String) = 1; fun run(a: String, b: String) = 2" + wrapper.suffix
			result, err := NewKotlinExtractor().Extract("overload.kt", []byte(source), nil)
			require.NoError(t, err)
			var nodes []*basetypes.Node
			for _, node := range result.Nodes {
				if node.Name == "run" && node.Kind == wrapper.kind {
					nodes = append(nodes, node)
				}
			}
			require.Len(t, nodes, 2)
			require.NotEqual(t, nodes[0].ID, nodes[1].ID)
			require.Equal(t, "1", nodes[0].ArgCount.String())
			require.Equal(t, "2", nodes[1].ArgCount.String())
			require.Equal(t, 1, nodes[0].StartLine)
			require.Equal(t, 1, nodes[1].StartLine)
			require.Less(t, nodes[0].StartCol, nodes[1].StartCol)
		})
	}
}
