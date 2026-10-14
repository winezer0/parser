package basetypes

import "testing"

// TestKeywordArgumentIdentity keeps repeated sources assigned to distinct keyword names.
func TestKeywordArgumentIdentity(t *testing.T) {
	first := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, Meta: map[string]any{MetaArgIndex: 0, MetaArgumentName: "first"}}
	second := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, Meta: map[string]any{MetaArgIndex: 0, MetaArgumentName: "second"}}
	if EdgeKeyOf(first) == EdgeKeyOf(second) || DataflowEdgeIdentity(first) == DataflowEdgeIdentity(second) {
		t.Fatal("keyword arguments collapsed")
	}
	values := appendUniqueArgumentFacts(nil, CallArgumentFact{Source: "value", Meta: first.Meta}, CallArgumentFact{Source: "value", Meta: second.Meta}, CallArgumentFact{Source: "value", Meta: first.Meta})
	if len(values) != 2 || values[0].Meta[MetaArgumentName] != "first" || values[1].Meta[MetaArgumentName] != "second" {
		t.Fatalf("facts=%+v", values)
	}
}

// TestArgumentPersistenceIdentity preserves repeated sources in distinct argument slots.
func TestArgumentPersistenceIdentity(t *testing.T) {
	first := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, Meta: map[string]any{MetaArgIndex: 1}}
	second := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, Meta: map[string]any{MetaArgIndex: 2}}
	if EdgeKeyOf(first) == EdgeKeyOf(second) {
		t.Fatal("argument slots collapsed before parameter resolution")
	}
	if got := EdgeRelationIdentity(first); got != "argument:1" {
		t.Fatalf("slot identity=%q", got)
	}
	second.Meta[MetaArgIndex] = float64(1)
	if EdgeKeyOf(first) != EdgeKeyOf(second) {
		t.Fatal("deserialized slot identity differs")
	}
}

func TestDataflowEdgeIdentitySeparatesBindings(t *testing.T) {
	first := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, Meta: map[string]any{
		MetaCallSiteID: "call-1", MetaArgIndex: 1,
	}}
	second := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, Meta: map[string]any{
		MetaCallSiteID: "call-2", MetaArgIndex: 2,
	}}
	if DataflowEdgeIdentity(first) == DataflowEdgeIdentity(second) {
		t.Fatal("different call-site bindings share one dataflow identity")
	}
}

func TestEdgeOverlayConflictKeepsDistinctBindings(t *testing.T) {
	base := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, SourceFile: "main.go", Line: 10, SourceCol: 4}
	first := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, SourceFile: "main.go", Line: 10, SourceCol: 4, Meta: map[string]any{MetaCallSiteID: "call-1", MetaArgIndex: 1}}
	second := &Edge{From: "value", To: "sink", Kind: EdgeArgOf, SourceFile: "main.go", Line: 10, SourceCol: 4, Meta: map[string]any{MetaCallSiteID: "call-2", MetaArgIndex: 2}}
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
