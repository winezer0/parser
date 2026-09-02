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
		{FlowCall, EdgeDispatchesTo, FlowForward},
		{FlowCall, EdgeRouteDispatches, FlowForward},
		{FlowCall, EdgeProvides, FlowReverse},
		{FlowCall, EdgeImports, FlowNone},
		{FlowData, EdgeWrites, FlowForward},
		{FlowData, EdgeReads, FlowReverse},
		{FlowEvent, EdgeRecvs, FlowNone},
	}
	for _, test := range tests {
		if got := FlowDirOf(test.profile, test.kind); got != test.want {
			t.Fatalf("FlowDirOf(%q, %q) = %q, want %q", test.profile, test.kind, got, test.want)
		}
	}
}

func TestFlowKindsCallIncludesRuntimeAndDispatchEdges(t *testing.T) {
	kinds := make(map[EdgeKind]struct{})
	for _, kind := range FlowKinds(FlowCall) {
		kinds[kind] = struct{}{}
	}
	for _, kind := range []EdgeKind{EdgeCalls, EdgeInstantiates, EdgeSpawns, EdgeFrameworkEntry, EdgeDispatchesTo, EdgeRouteDispatches} {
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

func TestProjectionEdges(t *testing.T) {
	if !IsProjectionEdge(EdgeDispatchesTo) || !IsProjectionEdge(EdgeRouteDispatches) {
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
