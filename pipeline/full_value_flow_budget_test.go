package pipeline

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestApplyFullValueFlowComplexityBudgetDropsExpensiveOwners verifies metric admission limits.
func TestApplyFullValueFlowComplexityBudgetDropsExpensiveOwners(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "cheap", Meta: map[string]any{basetypes.MetaComplexity: 3, basetypes.MetaLoopDepth: 1}},
		{ID: "complex", Meta: map[string]any{basetypes.MetaComplexity: 20, basetypes.MetaLoopDepth: 1}},
		{ID: "nested", Meta: map[string]any{basetypes.MetaComplexity: 3, basetypes.MetaLoopDepth: 5}},
	}}
	ctx := &basetypes.HandlerCtx{
		FullValueFlowCandidates:    map[string]bool{"cheap": true, "complex": true, "nested": true},
		FullValueFlowMaxComplexity: 10,
		FullValueFlowMaxLoopDepth:  3,
	}
	applyFullValueFlowComplexityBudget(result, ctx)
	if !ctx.FullValueFlowCandidates["cheap"] || ctx.FullValueFlowCandidates["complex"] || ctx.FullValueFlowCandidates["nested"] {
		t.Fatalf("remaining candidates = %#v", ctx.FullValueFlowCandidates)
	}
}

// TestApplyFullValueFlowComplexityBudgetAcceptsCanonicalGoMetric verifies the Go metadata key.
func TestApplyFullValueFlowComplexityBudgetAcceptsCanonicalGoMetric(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{{
		ID:   "go-owner",
		Meta: map[string]any{basetypes.MetaCyclomaticComplexity: 12},
	}}}
	ctx := &basetypes.HandlerCtx{
		FullValueFlowCandidates:    map[string]bool{"go-owner": true},
		FullValueFlowMaxComplexity: 10,
	}

	applyFullValueFlowComplexityBudget(result, ctx)
	if ctx.FullValueFlowCandidates["go-owner"] {
		t.Fatal("canonical complexity metric was not enforced")
	}
}

// TestApplyFullValueFlowComplexityBudgetSelectsFileWideCandidates verifies budgets work without explicit IDs.
func TestApplyFullValueFlowComplexityBudgetSelectsFileWideCandidates(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "cheap", Kind: basetypes.KindFunction, Meta: map[string]any{basetypes.MetaComplexity: 2}},
		{ID: "complex", Kind: basetypes.KindMethod, Meta: map[string]any{basetypes.MetaComplexity: 20}},
	}}
	ctx := basetypes.NewHandlerCtx()
	ctx.FullValueFlowMaxComplexity = 10
	applyFullValueFlowComplexityBudget(result, ctx)
	if !ctx.FullValueFlowCandidates["cheap"] || ctx.FullValueFlowCandidates["complex"] {
		t.Fatalf("file-wide candidates = %#v", ctx.FullValueFlowCandidates)
	}
}

// TestRunStagesReportsUnboundedFullValueFlowCandidates verifies stats for file-wide flow.
func TestRunStagesReportsUnboundedFullValueFlowCandidates(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "first", Kind: basetypes.KindFunction},
		{ID: "second", Kind: basetypes.KindMethod},
	}}
	ctx := basetypes.NewHandlerCtx()
	stages := []pipelineStage{{id: StageFullValueFlow, run: func() {}}}
	runStages(stages, &result.Timing, result, ExtractOptions{}, ctx)
	if result.FullValueFlow.CandidateCount != 2 || result.FullValueFlow.ExecutedCandidateCount != 2 {
		t.Fatalf("full-flow stats = %#v, want two candidates", result.FullValueFlow)
	}
}
