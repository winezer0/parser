package basetypes

import "testing"

// TestFileQualitySummaryAggregatesStageEvidence verifies status precedence and diagnostics.
func TestFileQualitySummaryAggregatesStageEvidence(t *testing.T) {
	summary := NewFileQualitySummary("main.go", LanguageGo)
	summary.AddStage(StageReport{Stage: StageParse, Status: StageStatusSuccess})
	summary.AddStage(StageReport{
		Stage: StageFullValueFlow, Status: StageStatusPartial, Truncated: true,
		Diagnostics:           []StageDiagnostic{{Code: DiagnosticEdgeBudget, Count: 2}},
		UnsupportedConstructs: []string{"dynamic_eval", "dynamic_eval"},
	})

	if summary.OverallStatus != StageStatusPartial || !summary.Truncated {
		t.Fatalf("summary status = %s truncated=%v, want partial/true", summary.OverallStatus, summary.Truncated)
	}
	if summary.DiagnosticCount(DiagnosticEdgeBudget) != 2 {
		t.Fatalf("edge budget diagnostic count = %d, want 2", summary.DiagnosticCount(DiagnosticEdgeBudget))
	}
	if len(summary.UnsupportedConstructs) != 1 || summary.UnsupportedConstructs[0] != "dynamic_eval" {
		t.Fatalf("unsupported constructs = %#v, want one stable value", summary.UnsupportedConstructs)
	}
}

// TestFileQualitySummaryFailedStatusWins verifies terminal failures cannot be downgraded.
func TestFileQualitySummaryFailedStatusWins(t *testing.T) {
	summary := NewFileQualitySummary("main.go", LanguageGo)
	summary.SetOverallStatus(StageStatusFailed)
	summary.AddStage(StageReport{Stage: StageFinalize, Status: StageStatusSuccess})
	if summary.OverallStatus != StageStatusFailed {
		t.Fatalf("overall status = %s, want failed", summary.OverallStatus)
	}
}
