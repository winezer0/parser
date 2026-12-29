package golang

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoExpandedContentFacts retains actual slice content without claiming a scalar argument identity.
func TestGoExpandedContentFacts(t *testing.T) {
	const source = "package demo\nfunc run(parts []string) { consume(parts...) }\n"
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"base": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(options).Extract("expanded.go", []byte(source), nil)
			require.NoError(t, err)
			var arguments []*basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.To).Name == "consume" {
					arguments = append(arguments, edge)
				}
			}
			require.Len(t, arguments, 1)
			require.Equal(t, "parts", basetypes.ToNodeFromID(arguments[0].From).Name)
			require.Equal(t, basetypes.KindParam, basetypes.ToNodeFromID(arguments[0].From).NodeKind)
			require.Equal(t, true, arguments[0].Meta[basetypes.MetaCandidate])
			require.NotEmpty(t, arguments[0].Meta[basetypes.MetaCallerCallable])
			require.NotEmpty(t, arguments[0].Meta[basetypes.MetaCallSiteID])
			require.NotEmpty(t, arguments[0].Meta[basetypes.MetaOccurrenceID])
		})
	}
}
