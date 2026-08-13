package pipeline

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

func TestExtractOptionsDefaults(t *testing.T) {
	tests := []struct {
		name      string
		options   ExtractOptions
		full      bool
		base      bool
		returnsTo bool
	}{
		{name: "zero value", options: ExtractOptions{}, full: false, base: true, returnsTo: true},
		{name: "production defaults", options: DefaultExtractOptions(), full: false, base: true, returnsTo: true},
		{name: "explicit full flow", options: FullValueFlowOptions(), full: true, base: true, returnsTo: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.options.StageEnabled(StageValueFlow); got != tt.full {
				t.Fatalf("full value flow enabled = %t, want %t", got, tt.full)
			}
			if got := tt.options.StageEnabled(StageBaseValueFlow); got != tt.base {
				t.Fatalf("base value flow enabled = %t, want %t", got, tt.base)
			}
			if got := tt.options.StageEnabled(StageReturnsTo); got != tt.returnsTo {
				t.Fatalf("returns_to enabled = %t, want %t", got, tt.returnsTo)
			}
		})
	}
}

func TestFullValueFlowForCandidatesCopiesCandidates(t *testing.T) {
	options := FullValueFlowForCandidates(" function-a ", "function-a", "", "function-b")
	cloned := cloneExtractOptions(options)
	if !cloned.StageEnabled(StageValueFlow) || len(cloned.FullValueFlowCandidates) != 2 {
		t.Fatalf("cloned options = %#v", cloned)
	}
	options.FullValueFlowCandidates[0] = "changed"
	if cloned.FullValueFlowCandidates[0] != "function-a" {
		t.Fatalf("candidate slice was not copied: %#v", cloned.FullValueFlowCandidates)
	}
}

func TestCloneExtractOptionsPreservesStandaloneLimits(t *testing.T) {
	options := ExtractOptions{
		MaxFullValueFlowEdges:   7,
		FullValueFlowCandidates: []string{"worker"},
	}
	cloned := cloneExtractOptions(options)
	if cloned.MaxFullValueFlowEdges != options.MaxFullValueFlowEdges {
		t.Fatalf("edge limit = %d, want %d", cloned.MaxFullValueFlowEdges, options.MaxFullValueFlowEdges)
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
	if pipeline.SupportsStage(StageReturnsTo) {
		t.Fatal("returns_to must not be reported for a handler with base value flow")
	}
}

func TestSupportedStagesDoesNotPromoteReturnsToToBaseValueFlow(t *testing.T) {
	pipeline := NewExtractPipeline(&returnsOnlyStageHandler{})
	if pipeline.SupportsStage(StageBaseValueFlow) {
		t.Fatal("returns-only handler must not be reported as base value flow")
	}
	if !pipeline.SupportsStage(StageReturnsTo) {
		t.Fatal("returns-only handler must report returns_to")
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

type returnsOnlyStageHandler struct{}

func (h *returnsOnlyStageHandler) Language() string { return "returns-only" }

func (h *returnsOnlyStageHandler) Extensions() []string { return []string{".returns"} }

func (h *returnsOnlyStageHandler) Grammar() *tsitter.Language { return nil }

func (h *returnsOnlyStageHandler) ExtractNodes([]byte, *tsemitter.NodeEmitter, *basetypes.HandlerCtx) {
}

func (h *returnsOnlyStageHandler) ProcessReturnsTo([]byte, *tsemitter.NodeEmitter, *basetypes.HandlerCtx) {
}
