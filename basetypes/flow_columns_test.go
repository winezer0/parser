package basetypes

import (
	"reflect"
	"testing"
)

// TestRebuildFlowFactsKeepsSameLineOccurrences verifies edge-order independence and frozen coordinates.
func TestRebuildFlowFactsKeepsSameLineOccurrences(t *testing.T) {
	edges := []*Edge{
		{From: "first", To: "sink", Kind: EdgeArgOf, SourceFile: "main.go", Line: 4, SourceCol: 3},
		{From: "run", To: "sink", Kind: EdgeCalls, SourceFile: "main.go", Line: 4, SourceCol: 3},
		{From: "run", To: "sink", Kind: EdgeCalls, SourceFile: "main.go", Line: 4, SourceCol: 19},
		{From: "second", To: "sink", Kind: EdgeArgOf, SourceFile: "main.go", Line: 4, SourceCol: 19},
		{From: "sink", To: "result", Kind: EdgeReturnsTo, SourceFile: "main.go", Line: 4, SourceCol: 19},
		{From: "input", To: "local", Kind: EdgeValueFlow, SourceFile: "main.go", Line: 2, SourceCol: 7},
	}
	builder := &FlowFactBuilder{}
	builder.Rebuild(edges)
	facts := builder.Snapshot()
	want := []CallFact{
		{Caller: "run", Callee: "sink", CallLine: 4, CallCol: 3, Arguments: []string{"first"}, ArgumentFacts: []CallArgumentFact{{Source: "first"}}},
		{Caller: "run", Callee: "sink", CallLine: 4, CallCol: 19, Arguments: []string{"second"}, ArgumentFacts: []CallArgumentFact{{Source: "second"}}, ResultTargets: []string{"result"}, ResultFacts: []CallResultFact{{Target: "result"}}},
	}
	if !reflect.DeepEqual(want, facts.Calls()) {
		t.Fatalf("calls = %+v, want %+v", facts.Calls(), want)
	}
	if !reflect.DeepEqual([]AssignmentFact{{Source: "input", Target: "local", Line: 2, SourceCol: 7}}, facts.Assignments()) {
		t.Fatalf("assignments = %+v", facts.Assignments())
	}
	if !reflect.DeepEqual([]ReturnFact{{Source: "sink", Target: "result", Line: 4, SourceCol: 19}}, facts.Returns()) {
		t.Fatalf("returns = %+v", facts.Returns())
	}
	builder.Reset()
	if !reflect.DeepEqual(want, facts.Calls()) {
		t.Fatal("snapshot changed after builder reset")
	}
}

// TestFrozenCallCompletionKeepsOccurrenceIdentity verifies immutable Base/Full handoff for nested calls.
func TestFrozenCallCompletionKeepsOccurrenceIdentity(t *testing.T) {
	builder := &FlowFactBuilder{}
	builder.BeginCollection()
	inner := CallFact{Caller: "run", Callee: "sink", CallLine: 4, CallCol: 3, CallSiteID: "site", OccurrenceID: "inner", BaseComplete: true}
	outer := inner
	outer.OccurrenceID, outer.BaseComplete = "outer", false
	builder.AddCall(inner)
	builder.AddCall(outer)
	frozen := builder.Snapshot()
	for _, occurrence := range []string{"inner", "outer", "missing"} {
		want := occurrence == "inner"
		if got := builder.HasBaseCompleteCallAtIdentity("run", "sink", 4, 3, "site", occurrence); got != want {
			t.Fatalf("mutable completion %s = %v", occurrence, got)
		}
		if got := frozen.HasBaseCompleteCallAtIdentity("run", "sink", 4, 3, "site", occurrence); got != want {
			t.Fatalf("frozen completion %s = %v", occurrence, got)
		}
	}
	partial := inner
	partial.BaseComplete = false
	partial.Arguments = []string{"input"}
	partial.ArgumentFacts = []CallArgumentFact{{Source: "input", Position: 1}}
	partial.ResultFacts = []CallResultFact{{Source: "sink", Target: "value", Position: 0}}
	partial.CalleeNode = ToNode{Name: "sink", NodeKind: KindFunction}
	partial.Semantic = FlowSemanticFact{Category: "test"}
	builder.AddCall(partial)
	if len(builder.Calls) != 2 || builder.HasBaseCompleteCallAtIdentity("run", "sink", 4, 3, "site", "inner") {
		t.Fatalf("partial observation did not invalidate only the inner call: %+v", builder.Calls)
	}
	if !frozen.HasBaseCompleteCallAtIdentity("run", "sink", 4, 3, "site", "inner") {
		t.Fatal("frozen completion changed with builder")
	}
	if !reflect.DeepEqual([]CallFact{inner, outer}, frozen.Calls()) {
		t.Fatalf("frozen calls mutated: %+v", frozen.Calls())
	}
}
