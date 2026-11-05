package php

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPGeneratorBudget retains actual payload proof and exposes incomplete bounded extraction.
func TestPHPGeneratorBudget(t *testing.T) {
	for _, limit := range []int{0, 1} {
		options := pipeline.FullValueFlowOptions()
		options.MaxAsyncBindings = limit
		result, err := NewPHPExtractorWithOptions(options).Extract("generator.php", []byte("<?php function values($first, $second): Generator { yield $first; yield $second; }"), nil)
		require.NoError(t, err)
		var names []string
		for _, edge := range result.Edges {
			if edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionAsync {
				require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
				names = append(names, basetypes.ToNodeFromID(edge.From).Name)
			}
		}
		if limit == 1 {
			require.Equal(t, []string{"first"}, names)
			require.True(t, result.Quality.Truncated)
		} else {
			require.Equal(t, []string{"first", "second"}, names)
		}
	}
}
