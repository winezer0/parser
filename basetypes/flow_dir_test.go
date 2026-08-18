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

func TestProjectionEdges(t *testing.T) {
	if !IsProjectionEdge(EdgeDispatchesTo) || !IsProjectionEdge(EdgeRouteDispatches) {
		t.Fatal("query projection edges must be classified")
	}
	if IsProjectionEdge(EdgeCalls) {
		t.Fatal("persisted calls edge must not be a projection")
	}
}
