package python

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestWithBindingIsCandidate checks both call and variable managers in each extraction mode.
func TestWithBindingIsCandidate(t *testing.T) {
	source := []byte("def run(manager):\n    with manager as first, factory(first) as second:\n        pass\n    with manager as (third, fourth):\n        return second\n")
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("with.py", source, nil)
			require.NoError(t, err)
			for name, line := range map[string]int{"first": 2, "second": 2, "third": 4, "fourth": 4} {
				var id string
				for _, gap := range result.Quality.Diagnostics {
					if gap.Code == basetypes.GapValueDefinitionMissing && gap.Symbol == name && gap.Line == line && gap.Column > 0 {
						id = gap.NodeID
					}
				}
				require.NotEmpty(t, id)
				var candidate bool
				for _, edge := range result.Edges {
					candidate = candidate || edge.Kind == basetypes.EdgeValueFlow && edge.To == id && edge.Meta[basetypes.MetaCandidate] == true && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate && edge.SourceCol > 0
				}
				require.True(t, candidate, "%s %s", name, id)
			}
		})
	}
}

// TestWithAttributeTargetReportsGap avoids treating an attribute owner as an assigned local.
func TestWithAttributeTargetReportsGap(t *testing.T) {
	result, err := NewPythonExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("with.py", []byte("def run(manager, obj):\n    with manager as obj.attr:\n        pass\n"), nil)
	require.NoError(t, err)
	var found bool
	for _, gap := range result.Quality.Diagnostics {
		found = found || gap.Code == basetypes.GapValueDefinitionMissing && gap.Line == 2 && gap.Column > 0
	}
	require.True(t, found)
}
