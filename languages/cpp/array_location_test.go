package cpp

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppArrayLocationEvidence checks actual native index fields and alias/copy operation provenance.
func TestCppArrayLocationEvidence(t *testing.T) {
	source, err := os.ReadFile("../../../vulndemo/others/full-value-flow/cpp/flow.cpp")
	require.NoError(t, err)
	for _, fullOnly := range []bool{false, true} {
		options := pipeline.FullValueFlowOptions()
		if fullOnly {
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
		}
		result, err := NewCppExtractorWithOptions(options).Extract("flow.cpp", source, nil)
		require.NoError(t, err)
		owners := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindFunction {
				owners[node.Name] = node.ID
			}
		}
		for _, tc := range []struct{ name, index string }{
			{"array_same", "0"}, {"array_distinct", "1"}, {"array_alias", "0"}, {"array_overwrite", "0"},
			{"array_initializer", "0"}, {"array_initializer_distinct", "1"}, {"array_unknown_write", "0"}, {"array_unknown_read", ""},
			{"initializer_call", "0"}, {"initializer_call_isolation", "1"}, {"array_reference", "0"}, {"array_radix", "8"}, {"array_radix_distinct", "10"},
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
				want := basetypes.ValueKey{}
				if tc.index != "" {
					want = basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: tc.index}
				}
				require.Equal(t, want.Identity(), read.Meta[basetypes.MetaContainerKey])
			})
		}
	}
}
