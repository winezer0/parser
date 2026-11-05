package golang

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoLoopCarriedLocationEvidence checks real back edges and rejects writes occurring after the loop.
func TestGoLoopCarriedLocationEvidence(t *testing.T) {
	source, err := os.ReadFile("../../../vulndemo/others/full-value-flow/go/loop.go")
	require.NoError(t, err)
	for _, fullOnly := range []bool{false, true} {
		options := pipeline.FullValueFlowOptions()
		if fullOnly {
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
		}
		result, err := NewGoExtractorWithOptions(options).Extract("loop.go", source, nil)
		require.NoError(t, err)
		owners := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindFunction {
				owners[node.Name] = node.ID
			}
		}
		for _, tc := range []struct {
			name string
			want bool
		}{
			{"loop_field", true}, {"loop_key", true}, {"loop_nested", true}, {"loop_chain", true},
			{"loop_distinct", false}, {"loop_after", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				require.NotEmpty(t, owners[tc.name])
				found := false
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeValueFlow {
						continue
					}
					write, read := result.NodeByID(edge.From), result.NodeByID(edge.To)
					if write == nil || read == nil || read.Meta[basetypes.MetaCallerCallable] != owners[tc.name] ||
						write.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessWrite || read.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessRead {
						continue
					}
					require.Equal(t, write.StartLine, read.StartLine)
					require.Greater(t, write.StartCol, read.StartCol)
					require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
					found = true
				}
				require.Equal(t, tc.want, found)
			})
		}
	}
}
