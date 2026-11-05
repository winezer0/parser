package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	phpts "github.com/winezer0/parser/tsitter/php"
)

// TestPHPDynamicBindingBudgetReportsIncompleteFlow keeps exhausted candidates visible.
func TestPHPDynamicBindingBudgetReportsIncompleteFlow(t *testing.T) {
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(phpts.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("<?php $value = 1;"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	w := &phpFlowWalker{ownerID: "owner", filePath: "budget.php", dynamicBindingEdges: valueflow.DefaultLimits().MaxStates,
		em: tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Result: result, FilePath: "budget.php", Language: basetypes.LanguagePHP})}
	w.phpDynamicEdge(tree.RootNode(), "source", "target")
	w.phpDynamicEdge(tree.RootNode(), "source", "target")
	require.True(t, result.Quality.Truncated)
	require.Empty(t, result.Edges)
	require.Len(t, result.Quality.Diagnostics, 1)
	require.Equal(t, basetypes.GapValueBindingBudget, result.Quality.Diagnostics[0].Code)
	require.Equal(t, "budget.php", result.Quality.Diagnostics[0].FilePath)
}
