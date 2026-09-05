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
	result := &basetypes.ExtractionResult{Quality: basetypes.NewFileQualitySummary("main.go", basetypes.LanguageGo), Nodes: []*basetypes.Node{
		{ID: "first", Kind: basetypes.KindFunction},
		{ID: "second", Kind: basetypes.KindMethod},
	}}
	ctx := basetypes.NewHandlerCtx()
	stages := []pipelineStage{{id: StageFullValueFlow, run: func() {}}}
	runStages(stages, &result.Timing, result, ExtractOptions{}, ctx)
	if result.FullValueFlow.CandidateCount != 2 || result.FullValueFlow.ExecutedCandidateCount != 2 {
		t.Fatalf("full-flow stats = %#v, want two candidates", result.FullValueFlow)
	}
	if len(result.Quality.StageReports) != 1 || result.Quality.StageReports[0].Status != basetypes.StageStatusSuccess {
		t.Fatalf("stage reports = %#v, want one successful full-flow stage", result.Quality.StageReports)
	}
}

func TestRunStagesOwnsHandlerDiagnostics(t *testing.T) {
	result := &basetypes.ExtractionResult{Quality: basetypes.NewFileQualitySummary("main.php", basetypes.LanguagePHP)}
	ctx := basetypes.NewHandlerCtx()
	stages := []pipelineStage{{id: StageBaseValueFlow, run: func() {
		ctx.ReportStageDiagnostic(basetypes.StageDiagnostic{Code: basetypes.DiagnosticBindingLookupFailed, Message: "missing binding"})
	}}}
	runStages(stages, &result.Timing, result, ExtractOptions{}, ctx)
	if len(result.Quality.StageReports) != 1 {
		t.Fatalf("stage reports=%#v, want one", result.Quality.StageReports)
	}
	report := result.Quality.StageReports[0]
	if report.Status != basetypes.StageStatusPartial || len(report.Diagnostics) != 1 || report.Diagnostics[0].Code != basetypes.DiagnosticBindingLookupFailed {
		t.Fatalf("stage report=%#v, want partial binding diagnostic", report)
	}
	if result.Quality.DiagnosticCount(basetypes.DiagnosticBindingLookupFailed) != 1 || result.Quality.OverallStatus != basetypes.StageStatusPartial {
		t.Fatalf("quality=%#v, want one aggregated partial diagnostic", result.Quality)
	}
}

// TestRunStagesReportsFullValueFlowTruncation verifies budget loss is explicit partial evidence.
func TestRunStagesReportsFullValueFlowTruncation(t *testing.T) {
	result := &basetypes.ExtractionResult{Quality: basetypes.NewFileQualitySummary("main.go", basetypes.LanguageGo)}
	ctx := basetypes.NewHandlerCtx()
	stages := []pipelineStage{{id: StageFullValueFlow, run: func() {
		result.AddEdge(&basetypes.Edge{From: "a", To: "b", Kind: basetypes.EdgeValueFlow})
		result.AddEdge(&basetypes.Edge{From: "a", To: "c", Kind: basetypes.EdgeValueFlow})
	}}}
	runStages(stages, &result.Timing, result, ExtractOptions{MaxFullValueFlowEdges: 1}, ctx)

	report := result.Quality.StageReports[0]
	if report.Status != basetypes.StageStatusPartial || !report.Truncated || report.Diagnostics[0].Code != basetypes.DiagnosticEdgeBudget {
		t.Fatalf("full-flow report = %#v, want partial edge-budget evidence", report)
	}
}
