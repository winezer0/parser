package pipeline

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

func TestExtractOptionsDefaults(t *testing.T) {
	tests := []struct {
		name    string
		options ExtractOptions
		full    bool
		base    bool
	}{
		{name: "zero value", options: ExtractOptions{}, full: false, base: true},
		{name: "production defaults", options: DefaultExtractOptions(), full: false, base: true},
		{name: "explicit full flow", options: FullValueFlowOptions(), full: true, base: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.options.StageEnabled(StageFullValueFlow); got != tt.full {
				t.Fatalf("full value flow enabled = %t, want %t", got, tt.full)
			}
			if got := tt.options.StageEnabled(StageBaseValueFlow); got != tt.base {
				t.Fatalf("base value flow enabled = %t, want %t", got, tt.base)
			}
		})
	}
}

func TestFullValueFlowForCandidatesCopiesCandidates(t *testing.T) {
	options := FullValueFlowForCandidates(" function-a ", "function-a", "", "function-b")
	cloned := cloneExtractOptions(options)
	if !cloned.StageEnabled(StageFullValueFlow) || len(cloned.FullValueFlowCandidates) != 2 {
		t.Fatalf("cloned options = %#v", cloned)
	}
	options.FullValueFlowCandidates[0] = "changed"
	if cloned.FullValueFlowCandidates[0] != "function-a" {
		t.Fatalf("candidate slice was not copied: %#v", cloned.FullValueFlowCandidates)
	}
}

func TestCloneExtractOptionsPreservesStandaloneLimits(t *testing.T) {
	options := ExtractOptions{
		MaxFullValueFlowEdges:      7,
		MaxFullValueFlowCandidates: 3,
		MaxFullValueFlowComplexity: 9,
		MaxFullValueFlowLoopDepth:  4,
		FullValueFlowCandidates:    []string{"worker"},
	}
	cloned := cloneExtractOptions(options)
	if cloned.MaxFullValueFlowEdges != options.MaxFullValueFlowEdges {
		t.Fatalf("edge limit = %d, want %d", cloned.MaxFullValueFlowEdges, options.MaxFullValueFlowEdges)
	}
	if cloned.MaxFullValueFlowCandidates != options.MaxFullValueFlowCandidates {
		t.Fatalf("candidate limit = %d, want %d", cloned.MaxFullValueFlowCandidates, options.MaxFullValueFlowCandidates)
	}
	if cloned.MaxFullValueFlowComplexity != options.MaxFullValueFlowComplexity || cloned.MaxFullValueFlowLoopDepth != options.MaxFullValueFlowLoopDepth {
		t.Fatalf("complexity limits were not preserved: %#v", cloned)
	}
	if len(cloned.FullValueFlowCandidates) != 1 || cloned.FullValueFlowCandidates[0] != "worker" {
		t.Fatalf("candidates = %#v, want worker", cloned.FullValueFlowCandidates)
	}
	options.FullValueFlowCandidates[0] = "changed"
	if cloned.FullValueFlowCandidates[0] != "worker" {
		t.Fatal("candidate slice was not copied")
	}
}

func TestSupportedStagesUsesCapabilitiesAndPipelineOrder(t *testing.T) {
	handler := &stageCapabilityHandler{}
	pipeline := NewExtractPipeline(handler)
	want := []StageID{StageStructuralFacts, StageCalls, StageBaseValueFlow}
	got := pipeline.SupportedStages()
	if len(got) != len(want) {
		t.Fatalf("supported stage count = %d, want %d: %v", len(got), len(want), got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("supported stage %d = %s, want %s", index, got[index], want[index])
		}
	}
}

type stageCapabilityHandler struct{}

func (h *stageCapabilityHandler) Language() string { return "test" }

func (h *stageCapabilityHandler) Extensions() []string { return []string{".test"} }

func (h *stageCapabilityHandler) Grammar() *tsitter.Language { return nil }

func (h *stageCapabilityHandler) ExtractNodes([]byte, *tsemitter.NodeEmitter, *basetypes.HandlerCtx) {
}

func (h *stageCapabilityHandler) ProcessStructuralFacts([]byte, *tsemitter.NodeEmitter, *basetypes.HandlerCtx) {
}

func (h *stageCapabilityHandler) ProcessBaseValueFlow([]byte, *tsemitter.NodeEmitter, *basetypes.HandlerCtx) {
}

func (h *stageCapabilityHandler) ProcessCalls([]byte, *tsemitter.NodeEmitter, *basetypes.HandlerCtx) {
}

// TestOptionalStagesReportsExplicitCapabilityBoundaries verifies skipped and unsupported stages are not silent.
func TestOptionalStagesReportsExplicitCapabilityBoundaries(t *testing.T) {
	pipeline := NewExtractPipelineWithOptions(&stageCapabilityHandler{}, ExtractOptions{
		DisabledStages: map[StageID]bool{StageBaseValueFlow: true},
		EnabledStages:  map[StageID]bool{StageFullValueFlow: true},
	})
	stages := pipeline.optionalStages(nil, nil, basetypes.NewHandlerCtx(), nil)
	statuses := make(map[StageID]basetypes.StageStatus)
	for _, stage := range stages {
		statuses[stage.id] = stage.status
	}
	if statuses[StageBaseValueFlow] != basetypes.StageStatusSkipped {
		t.Fatalf("base value flow status = %s, want skipped", statuses[StageBaseValueFlow])
	}
	if statuses[StageFullValueFlow] != basetypes.StageStatusUnsupported {
		t.Fatalf("full value flow status = %s, want unsupported", statuses[StageFullValueFlow])
	}
}
