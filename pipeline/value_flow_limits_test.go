package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/pipeline"
)

// TestValueFlowLimits reaches the production emitter and persists a local state budget loss.
func TestValueFlowLimits(t *testing.T) {
	const source = `class Box { String first; String second; } class Use { String run(String input) { Box box = new Box(); box.first = input; box.second = input; return box.second; } }`
	options := pipeline.FullValueFlowOptions()
	options.ValueFlowLimits.MaxLocations = 1
	result, err := java.NewJavaExtractorWithOptions(options).Extract("limits.java", []byte(source), nil)
	require.NoError(t, err)
	require.True(t, result.Quality.Truncated)
	require.Positive(t, result.Quality.DiagnosticCount(basetypes.GapValueBindingBudget))
	var owner *basetypes.Node
	for _, node := range result.Nodes {
		if node.Name == "run" && node.Kind == basetypes.KindMethod {
			owner = node
		}
	}
	require.NotNil(t, owner)
	require.Contains(t, basetypes.ValueFlowGapCodes(owner), basetypes.GapValueBindingBudget)
	diagnostics, err := basetypes.ValueFlowDiagnostics(owner)
	require.NoError(t, err)
	var found bool
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == basetypes.GapValueBindingBudget {
			require.Equal(t, owner.ID, diagnostic.Symbol)
			require.Equal(t, "limits.java", diagnostic.FilePath)
			require.Positive(t, diagnostic.Column)
			found = true
		}
	}
	require.True(t, found, "budget loss must remain attributed to its actual callable")
	options.ValueFlowLimits.MaxLocations = -1
	_, err = java.NewJavaExtractorWithOptions(options).Extract("limits.java", []byte(source), nil)
	require.EqualError(t, err, "valueflow: limits must be positive")
	options.ValueFlowLimits.MaxLocations = 0
	options.MaxAsyncBindings = -1
	_, err = java.NewJavaExtractorWithOptions(options).Extract("limits.java", []byte(source), nil)
	require.EqualError(t, err, "pipeline: async binding limit must not be negative")
}

// TestAsyncBindingLimit reaches actual pending channel-read accounting.
func TestAsyncBindingLimit(t *testing.T) {
	const source = `package sample
func run() string { ch := make(chan string, 2); first := <-ch; second := <-ch; _ = first; return second }`
	options := pipeline.FullValueFlowOptions()
	options.MaxAsyncBindings = 1
	result, err := golang.NewGoExtractorWithOptions(options).Extract("async_limits.go", []byte(source), nil)
	require.NoError(t, err)
	require.True(t, result.Quality.Truncated)
	require.Positive(t, result.Quality.DiagnosticCount(basetypes.GapValueBindingBudget))
}
