package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestGoFullOnlyNestedCallInBinaryAssignmentFlowsToSink(t *testing.T) {
	source := []byte(`package sample
func source() string { return "input" }
func sink(value string) {}
func run() {
	query := "SELECT * FROM users WHERE id=" + source()
	sink(query)
}
`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewGoExtractorWithOptions(options).Extract("nested_assignment.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	queryID, sinkID, callResultID := "", "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "query" {
			queryID = node.ID
		}
		if node.Kind == basetypes.KindFunction && node.Name == "sink" {
			sinkID = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == goCallResultName {
			callResultID = node.ID
		}
	}
	if queryID == "" || sinkID == "" || callResultID == "" {
		t.Fatalf("query=%q sink=%q callResult=%q", queryID, sinkID, callResultID)
	}
	hasCallResultFlow, hasSinkArgument := false, false
	for _, edge := range result.Edges {
		switch edge.Kind {
		case basetypes.EdgeValueFlow:
			hasCallResultFlow = hasCallResultFlow || edge.From == callResultID && edge.To == queryID
		case basetypes.EdgeArgOf:
			hasSinkArgument = hasSinkArgument || edge.From == queryID && edge.To == sinkID
		}
	}
	if !hasCallResultFlow || !hasSinkArgument {
		t.Fatalf("nested call assignment flow missing: call_result->query=%v query->sink=%v", hasCallResultFlow, hasSinkArgument)
	}
}
