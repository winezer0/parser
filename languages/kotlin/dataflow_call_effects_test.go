package kotlin

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinOpaqueArrayCall checks possible writes and their timing in both flow stages.
func TestKotlinOpaqueArrayCall(t *testing.T) {
	const source = `fun run(reader: InputStream, input: String) {
    val buffer = ByteArray(4)
    val other = ByteArray(4)
    val alias = buffer
    val before = buffer[0]
    reader.fill(buffer, input)
    val after = alias[0]
    val unrelated = other[0]
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewKotlinExtractorWithOptions(options).Extract("array.kt", []byte(source), nil)
			require.NoError(t, err)
			var write *basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 6 {
					write = node
				}
			}
			require.NotNil(t, write)
			require.Equal(t, basetypes.ValueAssumptionOpaqueOutput, write.Meta[basetypes.MetaValueAssumption])
			var sourceCandidate, laterRead, unrelatedRead bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				sourceCandidate = sourceCandidate || edge.To == write.ID && basetypes.ToNodeFromID(edge.From).Name == "input" && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate
				laterRead = laterRead || edge.From == write.ID && edge.Line == 7
				unrelatedRead = unrelatedRead || edge.From == write.ID && (edge.Line == 5 || edge.Line == 8)
			}
			require.True(t, sourceCandidate)
			require.True(t, laterRead)
			require.False(t, unrelatedRead)
		})
	}
}
