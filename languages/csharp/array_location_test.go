package csharp

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpArrayLocationEvidence verifies native indexed operations, not scalar receiver shortcuts.
func TestCSharpArrayLocationEvidence(t *testing.T) {
	source, err := os.ReadFile("../../../vulndemo/others/full-value-flow/csharp/Flow.cs")
	require.NoError(t, err)
	result, err := NewCSharpExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("Flow.cs", source, nil)
	require.NoError(t, err)
	owners := make(map[string]string)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindFunction {
			owners[node.Name] = node.ID
		}
	}
	for _, tc := range []struct{ name, index string }{
		{"array_same", "0"}, {"array_distinct", "1"}, {"array_alias", "0"}, {"array_overwrite", "0"},
		{"array_initializer", "0"}, {"array_initializer_distinct", "1"}, {"array_unknown_write", "0"}, {"array_unknown_read", ""},
		{"initializer_call", "0"}, {"initializer_call_isolation", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NotEmpty(t, owners[tc.name])
			var reads []*basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaCallerCallable] == owners[tc.name] && node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead {
					reads = append(reads, node)
				}
			}
			require.Len(t, reads, 1)
			read := reads[0]
			require.NotEmpty(t, read.Meta[basetypes.MetaMemoryLocation])
			require.Positive(t, read.StartLine)
			require.Positive(t, read.StartCol)
			require.NotContains(t, read.Meta, basetypes.MetaFieldPath)
			if tc.index == "" {
				require.Equal(t, "", read.Meta[basetypes.MetaContainerKey])
				require.Equal(t, basetypes.ValueKeyUnknown, read.Meta[basetypes.MetaContainerKeyState])
				require.Equal(t, basetypes.ValueProofCandidate, read.Meta[basetypes.MetaValueProof])
			} else {
				require.Equal(t, (basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: tc.index}).Identity(), read.Meta[basetypes.MetaContainerKey])
				require.Equal(t, basetypes.ValueKeyKnown, read.Meta[basetypes.MetaContainerKeyState])
			}
		})
	}
}
