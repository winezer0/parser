package basetypes

import "testing"

func TestFlowFactCacheRebuildsCallAndFlowFacts(t *testing.T) {
	cache := &FlowFactCache{}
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

func TestFlowFactCacheCollectionPreservesFacts(t *testing.T) {
	cache := &FlowFactCache{}
	cache.BeginCollection()
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 5})
	cache.AddAssignment(AssignmentFact{Source: "a", Target: "b", Line: 6})
	cache.AddReturn(ReturnFact{Source: "b", Target: "caller", Line: 7})

	cache.Rebuild([]*Edge{{From: "other", To: "ignored", Kind: EdgeValueFlow, Line: 1}})
	if !cache.Collected || len(cache.Calls) != 1 || len(cache.Assignments) != 1 || len(cache.Returns) != 1 {
		t.Fatalf("collected facts were rebuilt: %#v", cache)
	}
}

func TestFlowFactCacheFindsBaseCompleteCall(t *testing.T) {
	cache := &FlowFactCache{}
	cache.BeginCollection()
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 5, BaseComplete: true})
	if !cache.HasBaseCompleteCall("caller", "callee", 5) {
		t.Fatal("base-complete call was not found")
	}
	if cache.HasBaseCompleteCall("caller", "other", 5) {
		t.Fatal("unrelated call was found")
	}
}

// TestFlowFactCacheIndexesCollectedCalls verifies constant-time call indexing and merging.
func TestFlowFactCacheIndexesCollectedCalls(t *testing.T) {
	cache := &FlowFactCache{}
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

func TestFlowFactCacheMergesPartialCallFacts(t *testing.T) {
	cache := &FlowFactCache{}
	cache.BeginCollection()
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 9, BaseComplete: true, ArgumentFacts: []CallArgumentFact{{Source: "arg", Position: 0}}})
	cache.AddCall(CallFact{Caller: "caller", Callee: "callee", CallLine: 9, BaseComplete: true, ResultFacts: []CallResultFact{{Target: "result", Position: 0}}})
	if len(cache.Calls) != 1 || len(cache.Calls[0].ArgumentFacts) != 1 || len(cache.Calls[0].ResultFacts) != 1 {
		t.Fatalf("merged calls = %#v", cache.Calls)
	}
}
