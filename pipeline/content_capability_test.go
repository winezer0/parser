package pipeline

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

type contentCapabilityHandler struct {
	stageCapabilityHandler
	declared   basetypes.LanguageCapabilities
	closeError error
}

func (handler *contentCapabilityHandler) Capabilities() basetypes.LanguageCapabilities {
	return handler.declared
}
func (handler *contentCapabilityHandler) Close() error { return handler.closeError }

type opaqueContentExtractor struct{ *ExtractPipeline }

// TestContentCapabilityBoundaries keeps an enabled stage distinct from a supported stage and copies configuration.
func TestContentCapabilityBoundaries(t *testing.T) {
	failure := errors.New("close failed")
	handler := &contentCapabilityHandler{declared: basetypes.LanguageCapabilities{basetypes.CapabilityBaseValueFlow}, closeError: failure}
	original := NewExtractPipeline(handler)
	configured := ApplyExtractOptions(original, FullValueFlowOptions()).(*ExtractPipeline)
	require.False(t, original.StageEnabled(StageFullValueFlow))
	require.True(t, configured.StageEnabled(StageFullValueFlow))
	require.False(t, configured.SupportsStage(StageFullValueFlow))
	require.True(t, configured.SupportsStage(StageBaseValueFlow))
	require.False(t, configured.SupportsStage(StageID("unknown")))
	require.True(t, configured.SupportsCapability(basetypes.CapabilityBaseValueFlow))
	require.False(t, configured.SupportsCapability(basetypes.CapabilityFullValueFlow))
	capabilities := configured.Capabilities()
	capabilities[0] = basetypes.CapabilityFullValueFlow
	require.Equal(t, basetypes.LanguageCapabilities{basetypes.CapabilityBaseValueFlow}, handler.declared)
	require.Equal(t, "test", configured.Language())
	require.Equal(t, []string{".test"}, configured.Extensions())
	require.ErrorIs(t, configured.Close(), failure)
	opaque := &opaqueContentExtractor{original}
	require.Same(t, opaque, ApplyExtractOptions(opaque, FullValueFlowOptions()))
	require.Nil(t, NewExtractPipeline(&stageCapabilityHandler{}).Capabilities())
	require.Nil(t, (&ExtractPipeline{}).Capabilities())
	var absent *ExtractPipeline
	require.Nil(t, absent.Capabilities())
	require.NoError(t, absent.Close())
}

// TestContentMissingGrammarIsIncomplete preserves parse failure rather than returning an empty complete graph.
func TestContentMissingGrammarIsIncomplete(t *testing.T) {
	result, err := NewExtractPipeline(&stageCapabilityHandler{}).Run("missing.test", nil, nil)
	require.Error(t, err)
	require.NotNil(t, result)
	require.Positive(t, result.Quality.DiagnosticCount(basetypes.DiagnosticExtractionFailed))
	require.Empty(t, result.Nodes)
}
