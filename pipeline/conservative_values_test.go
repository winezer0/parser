package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/pipeline"
)

// TestConservativeFieldRead retains an actual unknown read without claiming its definition is complete.
func TestConservativeFieldRead(t *testing.T) {
	const source = `package sample
import "net/http"
func read(url string) { response, _ := http.Get(url); consume(response.Body) }`
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
			options := pipeline.DefaultExtractOptions()
			if full {
				options = pipeline.FullValueFlowOptions()
			}
			result, err := golang.NewGoExtractorWithOptions(options).Extract("unknown.go", []byte(source), nil)
			require.NoError(t, err)
			var fallback []*basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionOpaqueField {
					fallback = append(fallback, edge)
				}
			}
			if !full {
				require.Empty(t, fallback)
				return
			}
			require.Len(t, fallback, 1)
			edge := fallback[0]
			require.Equal(t, basetypes.EdgeValueFlow, edge.Kind)
			require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
			require.Equal(t, "Body", edge.Meta[basetypes.MetaFieldPath])
			require.Equal(t, edge.From, edge.Meta[basetypes.MetaMemoryLocation])
			require.Equal(t, "response", result.NodeByID(edge.From).Name)
			require.Equal(t, basetypes.ValueAccessRead, result.NodeByID(edge.To).Meta[basetypes.MetaValueAccess])
			require.Positive(t, result.Quality.DiagnosticCount(basetypes.GapValueDefinitionMissing))
			diagnostics, err := basetypes.ValueFlowDiagnostics(result.NodeByID(edge.To))
			require.NoError(t, err)
			require.NotEmpty(t, diagnostics)
			require.Equal(t, edge.To, diagnostics[0].NodeID)
		})
	}
}
