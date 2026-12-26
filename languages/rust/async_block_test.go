package rust

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustAsyncBlockOwnership preserves delayed body ownership in Base and Full modes.
func TestRustAsyncBlockOwnership(t *testing.T) {
	const source = "fn sink(value: &str) {} fn run(input: &str) { let pending = async move { sink(input); }; }"
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewRustExtractorWithOptions(options).Extract("block.rs", []byte(source), nil)
		require.NoError(t, err)
		if tree, ok := result.Tree.(*pipeline.ParseTree); ok {
			defer tree.Close()
		}
		closure := ""
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindClosure {
				require.Equal(t, basetypes.CallableAsyncDeferred, node.Meta[basetypes.MetaCallableExecution])
				closure = node.ID
			}
		}
		require.NotEmpty(t, closure)
		called := false
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "sink" {
				require.Equal(t, closure, edge.From)
				called = true
			}
			require.NotEqual(t, basetypes.EdgeSpawns, edge.Kind)
		}
		require.True(t, called)
		for _, gap := range result.Quality.Diagnostics {
			require.NotEqual(t, basetypes.DiagnosticAsyncExecutionUnproven, gap.Code)
		}
	}
}

// TestRustAwaitedBlockResult distinguishes a completed inline result from pending object creation.
func TestRustAwaitedBlockResult(t *testing.T) {
	for _, test := range []struct {
		name, source string
		awaited      bool
	}{
		{"direct", "async fn run(value: i32) -> i32 { return async { value }.await; }", true},
		{"parentheses", "async fn run(value: i32) -> i32 { return (async { value }).await; }", true},
		{"pending", "fn run(value: i32) { let pending = async { value }; }", false},
	} {
		for _, full := range []bool{false, true} {
			t.Run(test.name+map[bool]string{false: "/base", true: "/full"}[full], func(t *testing.T) {
				options := pipeline.DefaultExtractOptions()
				if full {
					options = pipeline.FullValueFlowOptions()
				}
				result, err := NewRustExtractorWithOptions(options).Extract("result.rs", []byte(test.source), nil)
				require.NoError(t, err)
				if tree, ok := result.Tree.(*pipeline.ParseTree); ok {
					defer tree.Close()
				}
				owner, param := "", ""
				for _, node := range result.Nodes {
					if node.Kind == basetypes.KindFunction && node.Name == "run" {
						owner = node.ID
					}
					if node.Kind == basetypes.KindParam && node.Name == "value" {
						param = node.ID
					}
				}
				require.NotEmpty(t, owner)
				require.NotEmpty(t, param)
				found := false
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
						require.Equal(t, param, edge.From)
						found = true
					}
				}
				require.Equal(t, test.awaited, found)
			})
		}
	}
}
