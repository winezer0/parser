package basetypes

import "testing"

func TestFlowFactBuilderRebuildsCallAndFlowFacts(t *testing.T) {
	cache := &FlowFactBuilder{}
	edges := []*Edge{
		{From: "caller", To: "callee", Kind: EdgeCalls, Line: 10},
		{From: "arg", To: "callee", Kind: EdgeArgOf, Line: 10},
		{From: "callee", To: "local", Kind: EdgeReturnsTo, Line: 10},
		{From: "arg", To: "local", Kind: EdgeValueFlow, Line: 10},
		{From: "arg", To: "local", Kind: EdgeValueFlow, Line: 10},
	}

	cache.Rebuild(edges)
	if len(cache.Calls) != 1 || len(cache.Calls[0].Arguments) != 1 || len(cache.Calls[0].ResultTargets) != 1 || len(cache.Calls[0].ArgumentFacts) != 1 || len(cache.Calls[0].ResultFacts) != 1 {
		t.Fatalf("calls = %#v, want one aggregated call", cache.Calls)
	}
	if len(cache.Assignments) != 2 || len(cache.Returns) != 1 {
		t.Fatalf("assignments=%d returns=%d, want 2 and 1", len(cache.Assignments), len(cache.Returns))
	}

	cache.Rebuild(nil)
	if len(cache.Calls) != 0 || len(cache.Assignments) != 0 || len(cache.Returns) != 0 {
		t.Fatalf("cache was not reset: %#v", cache)
	}
}

func TestFlowFactBuilderCollectionPreservesFacts(t *testing.T) {
	cache := &FlowFactBuilder{}
	cache.BeginCollection()
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 5})
	cache.AddAssignment(AssignmentFact{Source: "a", Target: "b", Line: 6})
	cache.AddReturn(ReturnFact{Source: "b", Target: "caller", Line: 7})

	cache.Rebuild([]*Edge{{From: "other", To: "ignored", Kind: EdgeValueFlow, Line: 1}})
	if !cache.Collected || len(cache.Calls) != 1 || len(cache.Assignments) != 1 || len(cache.Returns) != 1 {
		t.Fatalf("collected facts were rebuilt: %#v", cache)
	}
}

func TestFlowFactBuilderFindsBaseCompleteCall(t *testing.T) {
	cache := &FlowFactBuilder{}
	cache.BeginCollection()
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 5, BaseComplete: true})
	if !cache.HasBaseCompleteCall("caller", "callee", 5) {
		t.Fatal("base-complete call was not found")
	}
	if cache.HasBaseCompleteCall("caller", "other", 5) {
		t.Fatal("unrelated call was found")
	}
}

// TestFlowFactBuilderIndexesCollectedCalls verifies constant-time call indexing and merging.
func TestFlowFactBuilderIndexesCollectedCalls(t *testing.T) {
	cache := &FlowFactBuilder{}
	cache.BeginCollection()
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 7, BaseComplete: true})
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 7, Arguments: []string{"arg"}, BaseComplete: true})

	if !cache.HasBaseCompleteCall("caller", "callee", 7) {
		t.Fatal("expected indexed complete call")
	}
	if len(cache.Calls) != 1 || len(cache.Calls[0].Arguments) != 1 {
		t.Fatalf("calls = %#v, want one merged call with one argument", cache.Calls)
	}
	if cache.HasBaseCompleteCall("other", "callee", 7) {
		t.Fatal("unexpected match for a different caller")
	}
}

func TestFlowFactBuilderMergesPartialCallFacts(t *testing.T) {
	cache := &FlowFactBuilder{}
	cache.BeginCollection()
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 9, BaseComplete: true, ArgumentFacts: []CallArgumentFact{{Source: "arg", Position: 0}}})
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 9, BaseComplete: true, ResultFacts: []CallResultFact{{Target: "result", Position: 0}}})
	if len(cache.Calls) != 1 || len(cache.Calls[0].ArgumentFacts) != 1 || len(cache.Calls[0].ResultFacts) != 1 {
		t.Fatalf("merged calls = %#v", cache.Calls)
	}
}

func TestFlowFactBuilderSnapshotIsReadOnlyCopy(t *testing.T) {
	builder := &FlowFactBuilder{}
	builder.BeginCollection()
	builder.AddAssignment(AssignmentFact{Source: "source", Target: "target", Line: 3})

	snapshot := builder.Snapshot()
	assignments := snapshot.Assignments()
	if len(assignments) != 1 || assignments[0].Source != "source" {
		t.Fatalf("snapshot assignments = %#v", assignments)
	}
	assignments[0].Source = "changed"
	if got := snapshot.Assignments()[0].Source; got != "source" {
		t.Fatalf("snapshot returned mutable fact data: %q", got)
	}

	builder.AddAssignment(AssignmentFact{Source: "later", Target: "target", Line: 4})
	if got := len(snapshot.Assignments()); got != 1 {
		t.Fatalf("snapshot changed after builder mutation: %d facts", got)
	}
}
