package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSFunctionExpressionFullFlowCandidates keeps closure selection independent.
func TestJSFunctionExpressionFullFlowCandidates(t *testing.T) {
	source := []byte(`const first = function(input) {
    sink(input);
};
const second = function(input) {
    sink(input);
};`)
	initial, err := NewJavaScriptExtractor().Extract("candidate_closures.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[int]string{}
	for _, node := range initial.Nodes {
		if node.Kind == basetypes.KindClosure {
			owners[node.StartLine] = node.ID
		}
	}
	if owners[1] == "" || owners[4] == "" {
		t.Fatalf("missing closure identities: %#v", owners)
	}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
		stats   bool
	}{
		{name: "explicit", options: pipeline.FullValueFlowForCandidates(owners[1])},
		{name: "budgeted", options: pipeline.ExtractOptions{
			EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}, MaxFullValueFlowCandidates: 1,
		}, stats: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			mode.options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("candidate_closures.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			calls := map[int]string{}
			arguments := map[int]string{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && (edge.Line == 2 || edge.Line == 5) {
					calls[edge.Line] = edge.From
				}
				if edge.Kind == basetypes.EdgeArgOf && (edge.Line == 2 || edge.Line == 5) {
					arguments[edge.Line], _ = edge.Meta[basetypes.MetaCallerCallable].(string)
				}
			}
			if calls[2] != owners[1] || calls[5] != owners[4] || arguments[2] != owners[1] || arguments[5] != "" {
				t.Errorf("calls=%#v args=%#v, want both calls and first argument only", calls, arguments)
			}
			if mode.stats && (result.FullValueFlow.CandidateCount != 2 || result.FullValueFlow.CandidateRejectedCount != 1 || !result.FullValueFlow.CandidateBudgetHit) {
				t.Errorf("full-flow candidate budget = %#v, want 2/1/rejected", result.FullValueFlow)
			}
			if !mode.stats && (result.FullValueFlow.CandidateCount != 1 || result.FullValueFlow.ExecutedCandidateCount != 1) {
				t.Errorf("explicit closure candidate stats = %#v, want 1/1", result.FullValueFlow)
			}
		})
	}
}

// TestJSFunctionExpressionRejectedCandidateDoesNotRunFileWide guards empty selections.
func TestJSFunctionExpressionRejectedCandidateDoesNotRunFileWide(t *testing.T) {
	source := []byte(`const callback = function(input) {
    if (input) { sink(input); }
};`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options.MaxFullValueFlowComplexity = 1
	result, err := NewJavaScriptExtractorWithOptions(options).Extract("rejected_callback.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.FullValueFlow.ComplexityRejectedCount != 1 || result.FullValueFlow.ExecutedCandidateCount != 0 {
		t.Fatalf("full-flow stats = %#v, want one rejected and zero executed", result.FullValueFlow)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf || edge.Kind == basetypes.EdgeValueFlow || edge.Kind == basetypes.EdgeReturnsTo {
			t.Fatalf("rejected closure emitted full-flow edge: %#v", edge)
		}
	}
}

// TestJSEmittedArrowUsesOneFullFlowCandidate keeps its function and closure nodes
// from consuming two slots for the same body.
func TestJSEmittedArrowUsesOneFullFlowCandidate(t *testing.T) {
	source := []byte(`function outer() {
    const first = (input) => { sink(input); };
}
function second(input) { sink(input); }`)
	initial, err := NewJavaScriptExtractor().Extract("arrow_candidate.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var functionID, closureID string
	for _, node := range initial.Nodes {
		if node.Kind == basetypes.KindFunction && node.StartLine == 2 {
			functionID = node.ID
		}
		if node.Kind == basetypes.KindClosure && node.StartLine == 2 {
			closureID = node.ID
		}
	}
	if functionID == "" || closureID == "" {
		t.Fatalf("missing paired arrow identities: function=%q closure=%q", functionID, closureID)
	}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "unbounded", options: pipeline.FullValueFlowOptions()},
		{name: "explicit-function-id", options: pipeline.FullValueFlowForCandidates(functionID)},
		{name: "budgeted", options: pipeline.ExtractOptions{
			EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}, MaxFullValueFlowCandidates: 2,
		}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			mode.options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewJavaScriptExtractorWithOptions(mode.options).Extract("arrow_candidate.js", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			wantCandidates, wantExecuted, wantRejected := 1, 1, 0
			if mode.name == "unbounded" {
				wantCandidates, wantExecuted = 3, 3
			}
			if mode.name == "budgeted" {
				wantCandidates, wantExecuted, wantRejected = 3, 2, 1
			}
			if result.FullValueFlow.CandidateCount != wantCandidates || result.FullValueFlow.ExecutedCandidateCount != wantExecuted || result.FullValueFlow.CandidateRejectedCount != wantRejected {
				t.Errorf("candidate stats = %#v, want %d candidates, %d executed, %d rejected", result.FullValueFlow, wantCandidates, wantExecuted, wantRejected)
			}
			seenArrowArgument := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf {
					continue
				}
				if edge.Line == 2 {
					seenArrowArgument = true
					if edge.Meta[basetypes.MetaCallerCallable] != closureID {
						t.Errorf("arrow argument owner = %v, want %q", edge.Meta[basetypes.MetaCallerCallable], closureID)
					}
				}
				if edge.Line == 4 && mode.name != "unbounded" {
					t.Errorf("unselected second callable emitted argument: %#v", edge)
				}
			}
			if !seenArrowArgument {
				t.Error("selected arrow emitted no argument flow")
			}
		})
	}
}
