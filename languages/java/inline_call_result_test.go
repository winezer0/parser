package java

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaInlineArgumentResult distinguishes direct nested results from a prior local value.
func TestJavaInlineArgumentResult(t *testing.T) {
	const source = `class Flow { void run() { Object handler = Handlers.create(); consume(handler, Handlers.create()); } }`
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("inline.java", []byte(source), nil)
	require.NoError(t, err)
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || basetypes.ToNodeFromID(edge.To).Name != "consume" {
			continue
		}
		fact := basetypes.DataflowFactFromEdge(edge)
		seen[fact.ArgIndex] = fact.InlineCallResult
		if fact.InlineCallResult {
			bound := false
			for _, candidate := range result.Edges {
				if candidate.Kind == basetypes.EdgeReturnsTo && candidate.To == edge.From && candidate.Meta[basetypes.MetaReturnsToCall] == true {
					bound = true
				}
			}
			require.True(t, bound, "inline source has no actual call result binding")
		}
	}
	require.Equal(t, map[int]bool{1: false, 2: true}, seen)
}
