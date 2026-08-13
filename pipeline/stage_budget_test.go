package pipeline_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/pipeline"
)

func TestFullValueFlowBudgetKeepsOtherEdges(t *testing.T) {
	source := []byte("package sample\nfunc source() string { return \"x\" }\nfunc run(input string) { a := input; b := a; c := b; _ = source(); }\n")
	extractor := pipeline.NewExtractPipelineWithOptions(golang.NewGoHandler(), pipeline.ExtractOptions{
		EnabledStages:         map[pipeline.StageID]bool{pipeline.StageValueFlow: true},
		MaxFullValueFlowEdges: 1,
	})
	result, err := extractor.Extract("sample.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	valueFlows := 0
	calls := 0
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		switch edge.Kind {
		case basetypes.EdgeValueFlow:
			valueFlows++
		case basetypes.EdgeCalls:
			calls++
		}
	}
	if valueFlows > 3 {
		t.Fatalf("value_flow edges = %d, want base edges plus at most 1 full-flow edge", valueFlows)
	}
	if calls == 0 {
		t.Fatal("full-flow budget removed unrelated call edges")
	}
	hasSnapshot := false
	for _, stage := range result.Timing.Stages {
		if stage.Nodes > 0 && stage.Edges >= 0 {
			hasSnapshot = true
			break
		}
	}
	if !hasSnapshot {
		t.Fatal("stage snapshots were not recorded")
	}
}
