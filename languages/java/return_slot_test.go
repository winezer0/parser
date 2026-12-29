package java

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaReturnSlotFacts preserves the actual return slot in base, full and full-only extraction.
func TestJavaReturnSlotFacts(t *testing.T) {
	const source = `class Relay {
 static StringBuilder identity(StringBuilder value) {
  StringBuilder alias = value;
  return value;
 }
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(tc.options).Extract("Relay.java", []byte(source), nil)
			require.NoError(t, err)
			var returned *basetypes.Edge
			var assigned *basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || basetypes.ToNodeFromID(edge.From).Name != "value" {
					continue
				}
				switch basetypes.ToNodeFromID(edge.To).Name {
				case "identity":
					returned = edge
				case "alias":
					assigned = edge
				}
			}
			require.NotNil(t, returned)
			require.Equal(t, basetypes.KindParam, basetypes.ToNodeFromID(returned.From).NodeKind)
			require.Equal(t, 4, returned.Line)
			require.Equal(t, 10, returned.SourceCol)
			require.Equal(t, "Relay.java", returned.SourceFile)
			fact := basetypes.DataflowFactFromEdge(returned)
			require.True(t, fact.HasReturnIndex)
			require.Equal(t, 0, fact.ReturnIndex)
			require.NotNil(t, assigned)
			require.False(t, basetypes.DataflowFactFromEdge(assigned).HasReturnIndex)
		})
	}
}
