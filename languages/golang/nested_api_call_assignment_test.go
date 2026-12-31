package golang

import (
	"os"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestGoFullOnlyNestedMethodCallAssignmentFlowsToSink(t *testing.T) {
	source, err := os.ReadFile("../../../vulndemo/others/go-sec-code/pkg/handler/unsafe/sqli.go")
	if err != nil {
		t.Fatal(err)
	}
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewGoExtractorWithOptions(options).Extract("sqli.go", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	queryID, callResultID := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "querySQL" {
			queryID = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == goCallResultName && node.StartLine == 20 {
			callResultID = node.ID
		}
	}
	if queryID == "" || callResultID == "" {
		t.Fatalf("query=%q callResult=%q", queryID, callResultID)
	}
	hasPlaceholderReturn, hasAssignmentFlow := false, false
	for _, edge := range result.Edges {
		callee, _ := edge.Meta[basetypes.MetaCalleeTarget].(string)
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == callResultID &&
			edge.Meta[basetypes.MetaReturnsToCall] == true && !result.EndpointIdentity(callee).IsResolved &&
			result.EndpointIdentity(callee).SymbolName() == "Query" &&
			edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionOpaqueCall {
			hasPlaceholderReturn = true
		}
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == callResultID && edge.To == queryID {
			hasAssignmentFlow = true
		}
	}
	if !hasPlaceholderReturn || !hasAssignmentFlow {
		t.Fatalf("nested method call flow missing: placeholder return=%v assignment=%v", hasPlaceholderReturn, hasAssignmentFlow)
	}
}
