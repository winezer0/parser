package kotlin

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinIndexedLocationEvidence preserves native operations without inventing a proven array protocol.
func TestKotlinIndexedLocationEvidence(t *testing.T) {
	source, err := os.ReadFile("../../../vulndemo/others/full-value-flow/kotlin/flow.kt")
	require.NoError(t, err)
	for _, fullOnly := range []bool{false, true} {
		options := pipeline.FullValueFlowOptions()
		if fullOnly {
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
		}
		result, err := NewKotlinExtractorWithOptions(options).Extract("flow.kt", source, nil)
		require.NoError(t, err)
		owners := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindFunction {
				owners[node.Name] = node.ID
			}
		}
		for _, name := range []string{"array_same", "indexer_distinct_candidate", "array_alias", "array_unknown_write", "array_unknown_read", "indexer_weak_overwrite", "indexed_call", "indexer_call_distinct_candidate"} {
			t.Run(name, func(t *testing.T) {
				require.NotEmpty(t, owners[name])
				var reads []*basetypes.Node
				for _, node := range result.Nodes {
					if node.Meta[basetypes.MetaCallerCallable] == owners[name] && node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead {
						reads = append(reads, node)
					}
				}
				require.Len(t, reads, 1)
				read := reads[0]
				require.Positive(t, read.StartLine)
				require.Positive(t, read.StartCol)
				require.NotEmpty(t, read.Meta[basetypes.MetaMemoryLocation])
				require.Equal(t, basetypes.ValueKeyUnknown, read.Meta[basetypes.MetaContainerKeyState])
				require.Equal(t, basetypes.ValueProofCandidate, read.Meta[basetypes.MetaValueProof])
				require.Equal(t, basetypes.ValueAssumptionContainerProtocol, read.Meta[basetypes.MetaValueAssumption])
			})
		}
	}
}
