package kotlin

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinAssignmentPositions checks real source coordinates and owners in Base and Full facts.
func TestKotlinAssignmentPositions(t *testing.T) {
	const source = "fun copy(input: String): String {\n    val first = input\n    val second = first\n    return second\n}\n"
	for _, full := range []bool{false, true} {
		name := "base"
		options := pipeline.DefaultExtractOptions()
		if full {
			name, options = "full", pipeline.FullValueFlowOptions()
		}
		t.Run(name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(options).Extract("copy.kt", []byte(source), nil)
			require.NoError(t, err)
			actual := map[string][2]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				target := result.EdgeTargetIdentity(edge).Name
				if target != "first" && target != "second" {
					continue
				}
				require.Equal(t, "copy", result.EndpointIdentity(basetypes.DataflowFactFromEdge(edge).CallerCallable).Name)
				actual[target] = [2]int{edge.Line, edge.SourceCol}
			}
			require.Equal(t, map[string][2]int{"first": {2, 9}, "second": {3, 9}}, actual)
		})
	}
}
