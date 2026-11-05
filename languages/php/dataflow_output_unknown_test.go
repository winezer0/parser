package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPUnresolvedOutputHasLocatedGap(t *testing.T) {
	const source = `<?php
function capture($dynamic) {
    $dynamic();
    external_emitter();
    return ob_get_clean();
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("unknown.php", []byte(source), nil)
	require.NoError(t, err)
	want := map[int]bool{3: false, 4: false}
	for _, diagnostic := range result.Quality.Diagnostics {
		if diagnostic.Code == basetypes.GapOpaqueValueFlow && diagnostic.FilePath == "unknown.php" {
			if _, expected := want[diagnostic.Line]; expected {
				require.NotEmpty(t, diagnostic.Symbol)
				require.Greater(t, diagnostic.Column, 0)
				want[diagnostic.Line] = true
			}
		}
	}
	require.True(t, want[3], "dynamic call")
	require.True(t, want[4], "external call")
	require.Equal(t, basetypes.StageStatusPartial, result.Quality.OverallStatus)
}

func TestPHPDynamicStaticOutputCall(t *testing.T) {
	const source = `<?php
function capture($name) {
    ExternalProducer::$name();
    return ob_get_clean();
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("dynamic-output.php", []byte(source), nil)
	require.NoError(t, err)
	var occurrence string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 3 {
			target := basetypes.ToNodeFromID(edge.To)
			require.Equal(t, basetypes.KindMethod, target.NodeKind)
			require.Equal(t, "$name", target.Method)
			require.False(t, target.IsResolved)
			occurrence, _ = edge.Meta[basetypes.MetaOccurrenceID].(string)
		}
	}
	require.NotEmpty(t, occurrence)
	var captured, marked bool
	for _, node := range result.Nodes {
		calls, _ := node.Meta[basetypes.MetaPossibleOutputCalls].([]string)
		for _, call := range calls {
			captured = captured || call == occurrence && node.Name == phpPendingOutputName
			marked = marked || call == occurrence && node.Meta[basetypes.MetaPossibleOutputCallMarker] == true
		}
	}
	require.True(t, captured, "buffer read must retain the actual dynamic method occurrence")
	require.True(t, marked, "dynamic method marker must retain the actual occurrence")
}
