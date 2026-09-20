package basetypes

import "testing"

func TestFlowDirOf(t *testing.T) {
	tests := []struct {
		profile FlowProfile
		kind    EdgeKind
		want    FlowDir
	}{
		{FlowCall, EdgeCalls, FlowForward},
		{FlowCall, EdgeImplements, FlowReverse},
		{FlowCall, EdgeExtends, FlowReverse},
		{FlowCall, EdgeMethodDispatchTo, FlowForward},
		{FlowCall, EdgeRouteToHandler, FlowForward},
		{FlowCall, EdgeProvides, FlowReverse},
		{FlowCall, EdgeContains, FlowNone},
		{FlowData, EdgeWrites, FlowForward},
		{FlowData, EdgeReads, FlowReverse},
		{FlowGraph, EdgeRouteToHandler, FlowForward},
		{FlowGraph, EdgeValueFlow, FlowForward},
		{FlowTaint, EdgeMethodDispatchTo, FlowForward},
		{FlowTaint, EdgeRouteToHandler, FlowForward},
		{FlowTaint, EdgeValueFlow, FlowForward},
		{FlowTaint, EdgeReads, FlowReverse},
		{FlowTaint, EdgeWrites, FlowForward},
		{FlowEvent, EdgeRecvs, FlowNone},
	}
	for _, test := range tests {
		if got := FlowDirOf(test.profile, test.kind); got != test.want {
			t.Fatalf("FlowDirOf(%q, %q) = %q, want %q", test.profile, test.kind, got, test.want)
		}
	}
}

func TestFlowGraphIncludesCallAndDataWithoutStructuralEdges(t *testing.T) {
	for _, kind := range []EdgeKind{EdgeCalls, EdgeRouteToHandler, EdgeMethodDispatchTo, EdgeValueFlow, EdgeArgOf} {
		if !IsFlowKind(FlowGraph, kind) {
			t.Fatalf("FlowGraph does not contain %q", kind)
		}
	}
	for _, kind := range []EdgeKind{EdgeProvides, EdgeImplements, EdgeExtends} {
		if IsFlowKind(FlowGraph, kind) {
			t.Fatalf("FlowGraph must not contain structural edge %q", kind)
		}
	}
}

func TestFlowKindsTaintIncludesContextAndDataEdges(t *testing.T) {
	kinds := make(map[EdgeKind]struct{})
	for _, kind := range FlowKinds(FlowTaint) {
		kinds[kind] = struct{}{}
	}
	for _, kind := range []EdgeKind{EdgeCalls, EdgeMethodDispatchTo, EdgeRouteToHandler, EdgeValueFlow, EdgeArgOf} {
		if _, ok := kinds[kind]; !ok {
			t.Fatalf("FlowKinds(FlowTaint) does not contain %q", kind)
		}
	}
	for _, kind := range []EdgeKind{EdgeProvides, EdgeImplements, EdgeExtends} {
		if _, ok := kinds[kind]; ok {
			t.Fatalf("FlowKinds(FlowTaint) must not contain structural edge %q", kind)
		}
	}
	for _, kind := range []EdgeKind{EdgeReads, EdgeWrites} {
		if _, ok := kinds[kind]; !ok {
			t.Fatalf("FlowKinds(FlowTaint) must include memory candidate edge %q", kind)
		}
		if got := FlowDirOf(FlowTaint, kind); got == FlowNone {
			t.Fatalf("FlowDirOf(FlowTaint, %q) must retain the data-flow direction", kind)
		}
	}
}

func TestFlowKindClassification(t *testing.T) {
	if !IsCallFlowKind(EdgeMethodDispatchTo) || IsCallFlowKind(EdgeValueFlow) {
		t.Fatal("call-flow classification is incorrect")
	}
	if !IsDataFlowKind(EdgeValueFlow) || IsDataFlowKind(EdgeCalls) {
		t.Fatal("data-flow classification is incorrect")
	}
	if !IsFlowKind(FlowTaint, EdgeRouteToHandler) || IsFlowKind(FlowTaint, EdgeProvides) {
		t.Fatal("taint-flow classification is incorrect")
	}
}

func TestFlowTaintKeepsProfileSpecificDirections(t *testing.T) {
	if got := FlowDirOf(FlowTaint, EdgeProvides); got != FlowNone {
		t.Fatalf("FlowDirOf(FlowTaint, provides) = %q, want none", got)
	}
	if got := FlowDirOf(FlowTaint, EdgeImplements); got != FlowNone {
		t.Fatalf("FlowDirOf(FlowTaint, implements) = %q, want none", got)
	}
}

func TestFlowKindsCallIncludesRuntimeAndDispatchEdges(t *testing.T) {
	kinds := make(map[EdgeKind]struct{})
	for _, kind := range FlowKinds(FlowCall) {
		kinds[kind] = struct{}{}
	}
	for _, kind := range []EdgeKind{EdgeCalls, EdgeInstantiates, EdgeSpawns, EdgeFrameworkEntry, EdgeMethodDispatchTo, EdgeRouteToHandler} {
		if _, ok := kinds[kind]; !ok {
			t.Fatalf("FlowKinds(FlowCall) does not contain %q", kind)
		}
	}
	if _, ok := kinds[EdgeProvides]; ok {
		t.Fatal("FlowKinds(FlowCall) must not contain provides")
	}
	for _, kind := range []EdgeKind{EdgeExtends, EdgeImplements} {
		if _, ok := kinds[kind]; ok {
			t.Fatalf("FlowKinds(FlowCall) must not contain structural edge %q", kind)
		}
	}
}

func TestFlowKindSetUsesProfileKinds(t *testing.T) {
	callKinds := FlowKindSet(FlowCall)
	if _, ok := callKinds[string(EdgeCalls)]; !ok {
		t.Fatal("FlowKindSet(FlowCall) must contain calls")
	}
	if _, ok := callKinds[string(EdgeArgOf)]; ok {
		t.Fatal("FlowKindSet(FlowCall) must not contain data-flow edges")
	}
}

func TestEdgeKindStringsConvertsCanonicalKinds(t *testing.T) {
	got := EdgeKindStrings([]EdgeKind{EdgeCalls, EdgeValueFlow})
	want := []string{"calls", "value_flow"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("EdgeKindStrings() = %#v, want %#v", got, want)
	}
}

func TestGetVisualEdgeKindsReturnsStringKinds(t *testing.T) {
	got := GetVisualEdgeKinds()
	if len(got) != len(VisualEdgeKinds) || got[0] != string(EdgeCalls) {
		t.Fatalf("GetVisualEdgeKinds() = %#v", got)
	}
}

func TestFlowKindGroupsUseCanonicalNames(t *testing.T) {
	groups := FlowKindGroups(map[string]bool{
		string(EdgeCalls):    true,
		string(EdgeArgOf):    true,
		string(EdgeProvides): true,
	})
	if len(groups[FlowControlFlow]) != 1 || groups[FlowControlFlow][0] != string(EdgeCalls) {
		t.Fatalf("control-flow group = %#v", groups[FlowControlFlow])
	}
	if len(groups[FlowDataFlow]) != 1 || groups[FlowDataFlow][0] != string(EdgeArgOf) {
		t.Fatalf("data-flow group = %#v", groups[FlowDataFlow])
	}
}

func TestProjectionEdges(t *testing.T) {
	if !IsProjectionEdge(EdgeMethodDispatchTo) || !IsProjectionEdge(EdgeRouteToHandler) {
		t.Fatal("query projection edges must be classified")
	}
	if IsProjectionEdge(EdgeCalls) {
		t.Fatal("persisted calls edge must not be a projection")
	}
}

func TestEdgeKindRegistriesPartitionKnownKinds(t *testing.T) {
	persisted := KnownPersistedEdgeKinds()
	projections := KnownProjectionEdgeKinds()
	if len(persisted)+len(projections) != len(KnownEdgeKinds()) {
		t.Fatalf("registry partition has %d kinds, want %d", len(persisted)+len(projections), len(KnownEdgeKinds()))
	}

	seen := make(map[EdgeKind]struct{}, len(persisted))
	for _, kind := range persisted {
		if IsProjectionEdge(kind) {
			t.Fatalf("persisted registry contains projection kind %q", kind)
		}
		seen[kind] = struct{}{}
	}
	for _, kind := range projections {
		if !IsProjectionEdge(kind) {
			t.Fatalf("projection registry contains persisted kind %q", kind)
		}
		if _, duplicate := seen[kind]; duplicate {
			t.Fatalf("edge kind %q appears in both registries", kind)
		}
	}
}
