package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/pipeline"
)

// TestFileValueGapDoesNotAnnotateSharedBuiltin keeps a real field-read gap on
// the source use without attributing it to the shared Go type declaration.
func TestFileValueGapDoesNotAnnotateSharedBuiltin(t *testing.T) {
	const source = "package sample\nimport \"net/http\"\nfunc read(url string, b byte) byte { response, _ := http.Get(url); consume(response.Body); return b }"
	result, err := golang.NewGoExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("gap.go", []byte(source), nil)
	require.NoError(t, err)
	var catalog *basetypes.Node
	var sourceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Name == "byte" && n.Kind == basetypes.KindType && n.SystemLayer == basetypes.SystemLayerBuiltin {
			catalog = n
		}
	}
	for _, e := range result.Edges {
		if e.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionOpaqueField {
			sourceNode = result.NodeByID(e.To)
			break
		}
	}
	require.NotNil(t, catalog)
	require.Empty(t, catalog.FilePath)
	require.NotNil(t, sourceNode)
	require.Contains(t, basetypes.ValueFlowGapCodes(sourceNode), basetypes.GapValueDefinitionMissing)
	require.Positive(t, result.Quality.DiagnosticCount(basetypes.GapValueDefinitionMissing))
	require.NotContains(t, basetypes.ValueFlowGapCodes(catalog), basetypes.GapValueDefinitionMissing)
	diagnostics, err := basetypes.ValueFlowDiagnostics(sourceNode)
	require.NoError(t, err)
	require.NotEmpty(t, diagnostics)
	require.Equal(t, "gap.go", diagnostics[0].FilePath)
	require.Equal(t, sourceNode.ID, diagnostics[0].NodeID)
}
