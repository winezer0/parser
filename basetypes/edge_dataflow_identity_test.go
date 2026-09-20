package basetypes

import "testing"

func TestDataflowEdgeIdentitySeparatesBindings(t *testing.T) {
	first := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, Meta: map[string]any{
		MetaCallSiteID: "call-1", MetaArgIndex: 0,
	}}
	second := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, Meta: map[string]any{
		MetaCallSiteID: "call-2", MetaArgIndex: 1,
	}}
	if DataflowEdgeIdentity(first) == DataflowEdgeIdentity(second) {
		t.Fatal("different call-site bindings share one dataflow identity")
	}
}

func TestEdgeOverlayConflictKeepsDistinctBindings(t *testing.T) {
	base := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, SourceFile: "main.go", Line: 10, SourceCol: 4}
	first := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, SourceFile: "main.go", Line: 10, SourceCol: 4, Meta: map[string]any{MetaCallSiteID: "call-1", MetaArgIndex: 0}}
	second := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, SourceFile: "main.go", Line: 10, SourceCol: 4, Meta: map[string]any{MetaCallSiteID: "call-2", MetaArgIndex: 1}}
	if !EdgeOverlayConflict(base, first) {
		t.Fatal("unbound base edge must own the same structural fact")
	}
	if EdgeOverlayConflict(first, second) {
		t.Fatal("distinct call-site bindings must remain separate")
	}
	if EdgeOverlayIdentity(first) == EdgeOverlayIdentity(second) {
		t.Fatal("overlay identities collapsed distinct bindings")
	}
}
