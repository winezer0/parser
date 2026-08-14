package pipeline

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestFullValueFlowExecutionCountUsesCandidates verifies candidate-scoped accounting.
func TestFullValueFlowExecutionCountUsesCandidates(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "a", Kind: basetypes.KindFunction},
		{ID: "b", Kind: basetypes.KindMethod},
	}}
	ctx := basetypes.NewHandlerCtx()
	ctx.FullValueFlowCandidates["a"] = true
	if got := fullValueFlowExecutionCount(result, ctx); got != 1 {
		t.Fatalf("fullValueFlowExecutionCount() = %d, want 1", got)
	}
}

// TestCountNewValueFlowEdgesCountsOnlyStageOutput verifies stage-local edge accounting.
func TestCountNewValueFlowEdgesCountsOnlyStageOutput(t *testing.T) {
	edges := []*basetypes.Edge{
		{Kind: basetypes.EdgeCalls},
		{Kind: basetypes.EdgeValueFlow},
		{Kind: basetypes.EdgeArgOf},
		{Kind: basetypes.EdgeValueFlow},
	}
	if got := countNewValueFlowEdges(edges, 1); got != 2 {
		t.Fatalf("countNewValueFlowEdges() = %d, want 2", got)
	}
}
