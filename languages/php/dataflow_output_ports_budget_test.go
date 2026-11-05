package php

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	phpts "github.com/winezer0/parser/tsitter/php"
)

func TestPHPOutputPortBudgetReportsPartial(t *testing.T) {
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(phpts.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("<?php function target() {}"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	declaration := tree.RootNode().NamedChild(1)
	require.NotNil(t, declaration)
	result := &basetypes.ExtractionResult{}
	input := phpDataflowInput{filePath: "budget.php", em: tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{
		Result: result, FilePath: "budget.php", Language: basetypes.LanguagePHP}),
		functionBodies: &functions.FunctionBodyIndex{ByID: map[string]functions.FunctionBody{"target": {Declaration: declaration}}}}
	ports := map[string]string{}
	for i := 0; i < valueflow.DefaultLimits().MaxStates; i++ {
		ports[fmt.Sprintf("owner-%d", i)] = "existing"
	}
	phpAddOutputPort(input, "target", declaration, ports)
	require.Empty(t, ports["target"])
	require.True(t, result.Quality.Truncated)
	require.Equal(t, basetypes.StageStatusPartial, result.Quality.OverallStatus)
	require.Len(t, result.Quality.Diagnostics, 1)
	require.Equal(t, basetypes.GapValueBindingBudget, result.Quality.Diagnostics[0].Code)
	require.Equal(t, "budget.php", result.Quality.Diagnostics[0].FilePath)
	require.Equal(t, 1, result.Quality.Diagnostics[0].Line)
}

func TestPHPOutputPortSourceBudgetReportsPartial(t *testing.T) {
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(phpts.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("<?php echo $source;"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	walker := &phpFlowWalker{ownerID: "owner", filePath: "budget.php", outputPorts: map[string]string{"owner": "port"},
		em: tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Result: result, FilePath: "budget.php", Language: basetypes.LanguagePHP})}
	inputs := make([]string, valueflow.DefaultLimits().MaxStates+1)
	for i := range inputs {
		inputs[i] = fmt.Sprintf("source-%04d", i)
	}
	walker.phpRecordOutputPort(tree.RootNode(), inputs)
	require.Len(t, result.Edges, valueflow.DefaultLimits().MaxStates)
	for _, edge := range result.Edges {
		require.Equal(t, basetypes.ValueProofCandidate, edge.Meta[basetypes.MetaValueProof])
	}
	require.True(t, result.Quality.Truncated)
	require.Equal(t, basetypes.StageStatusPartial, result.Quality.OverallStatus)
	require.Len(t, result.Quality.Diagnostics, 1)
	require.Equal(t, basetypes.GapValueBindingBudget, result.Quality.Diagnostics[0].Code)
}

func TestPHPOutputMethodBindingBudgetReportsPartialOnce(t *testing.T) {
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(phpts.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("<?php Producer::emit();"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	result := &basetypes.ExtractionResult{}
	input := phpDataflowInput{filePath: "budget.php", em: tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Result: result})}
	budget := &phpOutputBindingBudget{used: valueflow.DefaultLimits().MaxStates - 1}
	require.True(t, budget.available(input, tree.RootNode()))
	budget.used++
	require.False(t, budget.available(input, tree.RootNode()))
	require.False(t, budget.available(input, tree.RootNode()))
	require.True(t, result.Quality.Truncated)
	require.Equal(t, basetypes.StageStatusPartial, result.Quality.OverallStatus)
	require.Len(t, result.Quality.Diagnostics, 1)
	require.Equal(t, basetypes.GapValueBindingBudget, result.Quality.Diagnostics[0].Code)
}

func TestPHPOutputCallSiteDistinguishesNestedCalls(t *testing.T) {
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(phpts.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte("<?php factory()();"))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	var calls []*tsitter.Node
	var walk func(*tsitter.Node)
	walk = func(node *tsitter.Node) {
		if node.Type() == "function_call_expression" {
			calls = append(calls, node)
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(tree.RootNode())
	require.Len(t, calls, 2)
	require.Equal(t, calls[0].StartPoint(), calls[1].StartPoint())
	require.NotEqual(t, phpOutputSite(calls[0]), phpOutputSite(calls[1]))
}
