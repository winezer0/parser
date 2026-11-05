package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPOutputCaptureExpressions(t *testing.T) {
	const source = `<?php
function nested($input) {
    echo $input;
    consume(ob_get_clean());
}
function direct($input) {
    print $input;
    return ob_get_clean();
}`
	for _, fullOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "base and full", true: "full only"}[fullOnly], func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			if fullOnly {
				options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			}
			result, err := NewPHPExtractorWithOptions(options).Extract("expressions.php", []byte(source), nil)
			require.NoError(t, err)
			var nestedRead, directRead string
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessRead {
					continue
				}
				owner, _ := node.Meta[basetypes.MetaCallerCallable].(string)
				storage, _ := node.Meta[basetypes.MetaMemoryLocation].(string)
				if owner == "" || basetypes.ToNodeFromID(storage).Name != phpOutputStorageName {
					continue
				}
				if node.StartLine == 4 && node.StartCol > 5 {
					nestedRead = node.ID
				}
				if node.StartLine == 8 {
					directRead = node.ID
				}
			}
			require.NotEmpty(t, nestedRead)
			require.NotEmpty(t, directRead)
			var nestedArgument, directReturn bool
			for _, edge := range result.Edges {
				nestedArgument = nestedArgument || edge.Kind == basetypes.EdgeArgOf && edge.From == nestedRead && basetypes.ToNodeFromID(edge.To).Name == "consume"
				directReturn = directReturn || edge.Kind == basetypes.EdgeValueFlow && edge.From == directRead && edge.Meta[basetypes.MetaValueProof] == basetypes.ValueProofCandidate && basetypes.ToNodeFromID(edge.To).Name == "direct"
			}
			require.True(t, nestedArgument)
			require.True(t, directReturn)
		})
	}
}
