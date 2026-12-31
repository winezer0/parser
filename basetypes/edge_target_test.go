package basetypes

import "testing"

func TestUnresolvedEdgeTargetRescopeAndRetarget(t *testing.T) {
	for _, mode := range []string{"encoded", "native"} {
		t.Run(mode, func(t *testing.T) {
			maxArgs := 2
			target := ToNode{NodeKind: KindFunction, ScopeID: "old", Language: LanguageGo,
				PkgName: "example.test/fixture", Name: "consume", ArgCount: &ArityRange{Min: 1, Max: &maxArgs}}
			edge := &Edge{From: "caller", Kind: EdgeCalls}
			if mode == "native" {
				target.ID = target.NativeNodeID()
				edge.To, edge.UnresolvedTarget = target.ID, target.Clone()
			} else {
				target.ID = target.InitToNodeID()
				edge.SetTarget(target)
			}
			originalID := edge.To
			copy := CloneEdgeWithMeta(edge, nil)
			copy.RescopeTarget("new")
			moved, unresolved := copy.UnresolvedTargetInfo()
			if !unresolved || moved.ScopeID != "new" || moved.Name != target.Name || copy.To == originalID {
				t.Fatalf("rescoped endpoint = %#v, edge = %#v", moved, copy)
			}
			if _, err := ParseNativeID(copy.To); (err == nil) != (mode == "native") {
				t.Fatalf("rescope changed endpoint encoding: %q", copy.To)
			}
			if err := copy.ValidateUnresolvedTarget(); err != nil {
				t.Fatal(err)
			}
			*copy.UnresolvedTarget.ArgCount.Max = 8
			if edge.UnresolvedTarget.ScopeID != "old" || *edge.UnresolvedTarget.ArgCount.Max != 2 {
				t.Fatal("rescoping or cloning mutated the original endpoint")
			}
			edge.SetTargetID(originalID)
			if !edge.HasUnresolvedTarget() {
				t.Fatal("assigning the same endpoint discarded its facts")
			}
			edge.SetTargetID("resolved")
			if edge.UnresolvedTarget != nil || edge.HasUnresolvedTarget() {
				t.Fatal("retargeted edge retained unresolved facts")
			}
		})
	}
}

func TestNativeUnresolvedDataflowFactRoundTrip(t *testing.T) {
	target := ToNode{NodeKind: KindFunction, Name: "consume", Language: LanguageGo, ScopeID: "scope"}
	target.ID = target.NativeNodeID()
	edge := &Edge{From: "source", To: target.ID, Kind: EdgeArgOf, UnresolvedTarget: target.Clone()}
	fact := CloneDataflowFact(DataflowFactFromEdge(edge))
	got := fact.ToEdge("resolved-source")
	if got.From != "resolved-source" || got.To != target.ID || !got.TargetIdentity().SameNodeIdentity(target) {
		t.Fatalf("round trip lost edge identity: %#v", got)
	}
	got.UnresolvedTarget.Name = "different"
	if got.ValidateUnresolvedTarget() == nil {
		t.Fatal("accepted target facts for a different identity")
	}
	if fact.UnresolvedTarget.Name != "consume" || edge.UnresolvedTarget.Name != "consume" {
		t.Fatal("fact or original edge shares the mutable target facts")
	}
}
