package java

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaOpaqueArrayCall verifies weak writes, prior reads and independent arrays in both stages.
func TestJavaOpaqueArrayCall(t *testing.T) {
	const source = `class Example {
  void run(Object reader, String input) {
    byte[] buffer = new byte[4];
    byte[] other = new byte[4];
    byte[] alias = buffer;
    byte before = buffer[0];
    reader.fill((buffer), input);
    byte after = alias[0];
    byte unrelated = other[0];
  }
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewJavaExtractorWithOptions(options).Extract("array.java", []byte(source), nil)
			require.NoError(t, err)
			var write *basetypes.Node
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaOutputArgument] == 1 && node.Meta[basetypes.MetaCallLine] == 7 {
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
				laterRead = laterRead || edge.From == write.ID && edge.Line == 8
				unrelatedRead = unrelatedRead || edge.From == write.ID && (edge.Line == 6 || edge.Line == 9)
			}
			require.True(t, sourceCandidate)
			require.True(t, laterRead)
			require.False(t, unrelatedRead)
		})
	}
}
