package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPInlineCallbackArgumentUsesDeclaration verifies callback identity without reading its body at registration.
func TestPHPInlineCallbackArgumentUsesDeclaration(t *testing.T) {
	const source = `<?php
function run($handle) {
    register_callback($handle, function ($payload) { return $payload; });
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("callback.php", []byte(source), nil)
			require.NoError(t, err)
			var closureID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure {
					closureID = node.ID
				}
			}
			require.NotEmpty(t, closureID)
			var bound bool
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 3 {
					continue
				}
				bound = bound || edge.From == closureID
				require.NotEqual(t, "payload", basetypes.ToNodeFromID(edge.From).Name)
			}
			require.True(t, bound)
		})
	}
}
