package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestGoExtractor_ValueFlowStageOption(t *testing.T) {
	src := []byte(`package sample
import "fmt"
func Sink(string) {}
func Source() string { return "value" }
func Run(input string) { copy := input; value := Source(); Sink(copy + value); _ = fmt.Errorf("request.failed") }
`)
	tests := []struct {
		name          string
		options       pipeline.ExtractOptions
		wantValueFlow bool
		wantReturnsTo bool
		wantFullStage bool
	}{
		{name: "default disables full value flow", wantValueFlow: true, wantReturnsTo: true},
		{
			name:          "disabled value flow keeps returns to",
			wantReturnsTo: true,
			options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{
				pipeline.StageValueFlow: true,
			}},
			wantValueFlow: true,
		},
		{
			name: "disabled value flow and returns to",
			options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{
				pipeline.StageValueFlow: true,
				pipeline.StageReturnsTo: true,
			}},
			wantValueFlow: true,
			wantReturnsTo: true,
		},
		{
			name:          "explicit full value flow",
			options:       pipeline.FullValueFlowOptions(),
			wantValueFlow: true,
			wantReturnsTo: true,
			wantFullStage: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(tt.options).Extract("sample.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(edgesOfKind(result.Edges, basetypes.EdgeValueFlow)) > 0; got != tt.wantValueFlow {
				t.Fatalf("value_flow present = %t, want %t", got, tt.wantValueFlow)
			}
			if got := len(edgesOfKind(result.Edges, basetypes.EdgeReturnsTo)) > 0; got != tt.wantReturnsTo {
				t.Fatalf("returns_to present = %t, want %t", got, tt.wantReturnsTo)
			}
			if len(edgesOfKind(result.Edges, basetypes.EdgeCalls)) == 0 {
				t.Fatal("calls should remain available")
			}
			if !containsNode(result.Nodes, basetypes.KindString, "request.failed") {
				t.Fatal("API flow string observation should remain available")
			}
			if len(edgesOfKind(result.Edges, basetypes.EdgeEmits)) == 0 {
				t.Fatal("API flow emission should remain available")
			}
			for _, stage := range []basetypes.StageID{basetypes.StageParse, basetypes.StageExtractNodes, basetypes.StageAPIFlow, basetypes.StageCalls, basetypes.StageFinalize} {
				if !containsStage(result.Timing.Stages, stage) {
					t.Fatalf("missing timing for stage %q", stage)
				}
			}
			if got := containsStage(result.Timing.Stages, basetypes.StageValueFlow); got != tt.wantFullStage {
				t.Fatalf("value flow timing present = %t, want %t", got, tt.wantValueFlow)
			}
			if !containsStage(result.Timing.Stages, basetypes.StageBaseValueFlow) {
				t.Fatal("base value flow timing should be recorded")
			}
			if result.Timing.Total <= 0 {
				t.Fatal("total extraction timing should be positive")
			}
		})
	}
}

func containsNode(nodes []*basetypes.Node, kind basetypes.NodeKind, name string) bool {
	for _, node := range nodes {
		if node.Kind == kind && node.Name == name {
			return true
		}
	}
	return false
}

func containsStage(stages []basetypes.StageTiming, want basetypes.StageID) bool {
	for _, stage := range stages {
		if stage.ID == want {
			return true
		}
	}
	return false
}
