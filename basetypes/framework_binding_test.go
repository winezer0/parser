package basetypes

import "testing"

func TestFrameworkBindingMetadataRoundTrip(t *testing.T) {
	want := FrameworkBinding{
		Kind: FrameworkBindingRoute, RegistrationID: "routes.go:10", RuntimeEntryID: "handler",
		SourceContractID: "http::GET::/users", TargetCallableID: "handler", TargetValueID: "request",
		TargetSlot: 1, HasTargetSlot: true, DispatchID: "dispatch", Status: FrameworkBindingAuthoritative, Evidence: "provides",
	}
	got, ok := FrameworkBindingFromMeta(ApplyFrameworkBinding(nil, want))
	if !ok || got != want || !got.Valid() {
		t.Fatalf("binding = %+v, ok=%t", got, ok)
	}
}

func TestFrameworkBindingRejectsCandidate(t *testing.T) {
	binding := FrameworkBinding{Kind: FrameworkBindingCallback, SourceContractID: "callback", RuntimeEntryID: "handler", TargetCallableID: "handler", Status: FrameworkBindingCandidate}
	if binding.Valid() {
		t.Fatal("candidate framework binding was authoritative")
	}
}

func TestFrameworkBindingSurvivesDuplicateEdgeMerge(t *testing.T) {
	existing := &Edge{From: "handler", To: "route", Kind: EdgeProvides, Meta: map[string]any{"parser": true}}
	incoming := &Edge{From: "handler", To: "route", Kind: EdgeProvides, Meta: ApplyFrameworkBinding(nil, FrameworkBinding{
		Kind: FrameworkBindingRoute, SourceContractID: "route", RuntimeEntryID: "handler",
		TargetCallableID: "handler", Status: FrameworkBindingAuthoritative,
	})}
	MergeDuplicateEdge(existing, incoming)
	binding, ok := FrameworkBindingFromMeta(existing.Meta)
	if !ok || !binding.Valid() {
		t.Fatalf("merged binding = %+v, ok=%t", binding, ok)
	}
}
