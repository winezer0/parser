package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpAwaitedCallResult retains await evidence in ordinary and using declarations.
func TestCSharpAwaitedCallResult(t *testing.T) {
	const source = `class User {
 async Task Run(HttpClient client) {
 var ordinary = await client.GetAsync("first");
 using var disposable = await client.GetAsync("second");
 }
}`
	result, err := NewCSharpExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("await.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []int{3, 4} {
		found := false
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReturnsTo && edge.Line == line {
				found = true
				if edge.Meta[basetypes.MetaCallResultAwaited] != true {
					t.Errorf("line %d lost await evidence: %+v", line, edge.Meta)
				}
			}
		}
		if !found {
			t.Errorf("line %d has no call result", line)
		}
	}
}

// TestCSharpReturnedCallRetainsOccurrenceIdentity aligns return flow with its originating call.
func TestCSharpReturnedCallRetainsOccurrenceIdentity(t *testing.T) {
	const source = `class User {
 string Echo(string value) { return value; }
 string Run(string input) { return Echo(input); }
}`
	for _, base := range []bool{true, false} {
		options := pipeline.FullValueFlowOptions()
		if !base {
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
		}
		result, err := NewCSharpExtractorWithOptions(options).Extract("result.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		var call, returned *basetypes.Edge
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls && edge.Line == 3 {
				call = edge
			}
			if edge.Kind == basetypes.EdgeReturnsTo && edge.Line == 3 && edge.Meta[basetypes.MetaReturnsToCall] == true {
				if returned != nil {
					t.Fatal("base and full stages duplicated the returned call")
				}
				returned = edge
			}
		}
		if call == nil || returned == nil {
			t.Fatalf("call=%v result=%v", call, returned)
		}
		if returned.SourceCol != 36 || returned.SourceCol != call.SourceCol || returned.From != call.To || returned.To != call.From || returned.Meta[basetypes.MetaCallerCallable] != call.From || returned.Meta[basetypes.MetaCalleeTarget] != call.To {
			t.Fatalf("call=%+v result=%+v", call, returned)
		}
	}
}
