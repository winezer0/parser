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

func TestNewAuthoritativeRouteBinding(t *testing.T) {
	binding := NewAuthoritativeRouteBinding("routes.go", 10, "http::GET::/users", "contract", "handler")
	if !binding.HasRouteIdentity() || binding.RegistrationID != "routes.go:10:http::GET::/users" ||
		binding.RuntimeEntryID != "handler" || binding.SourceContractID != "contract" || binding.DispatchID != "http::GET::/users" ||
		binding.Evidence != string(EdgeProvides) {
		t.Fatalf("route binding = %+v", binding)
	}
}

func TestFrameworkBindingRouteIdentityRequiresStableRegistration(t *testing.T) {
	tests := []struct {
		name    string
		binding FrameworkBinding
		want    bool
	}{
		{name: "complete", binding: NewAuthoritativeRouteBinding("routes.go", 10, "route", "contract", "handler"), want: true},
		{name: "missing registration", binding: FrameworkBinding{Kind: FrameworkBindingRoute, RuntimeEntryID: "handler", SourceContractID: "contract", TargetCallableID: "handler", DispatchID: "route", Status: FrameworkBindingAuthoritative}},
		{name: "missing dispatch", binding: FrameworkBinding{Kind: FrameworkBindingRoute, RegistrationID: "registration", RuntimeEntryID: "handler", SourceContractID: "contract", TargetCallableID: "handler", Status: FrameworkBindingAuthoritative}},
		{name: "candidate", binding: FrameworkBinding{Kind: FrameworkBindingRoute, RegistrationID: "registration", RuntimeEntryID: "handler", SourceContractID: "contract", TargetCallableID: "handler", DispatchID: "route", Status: FrameworkBindingCandidate}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.binding.HasRouteIdentity(); got != test.want {
				t.Fatalf("HasRouteIdentity() = %t, want %t", got, test.want)
			}
		})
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
