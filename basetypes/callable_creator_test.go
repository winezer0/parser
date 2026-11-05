package basetypes

import "testing"

// TestCallableCreatorContract requires complete, owned invocation identity and round-trip metadata.
func TestCallableCreatorContract(t *testing.T) {
	actual := CallableCreator{Caller: "caller", Callee: "factory", CallSite: "site", Occurrence: "site:0"}
	for _, test := range []struct {
		name    string
		creator CallableCreator
		valid   bool
	}{
		{"complete", actual, true},
		{"missing caller", CallableCreator{Callee: actual.Callee, CallSite: actual.CallSite, Occurrence: actual.Occurrence}, false},
		{"missing callee", CallableCreator{Caller: actual.Caller, CallSite: actual.CallSite, Occurrence: actual.Occurrence}, false},
		{"missing site", CallableCreator{Caller: actual.Caller, Callee: actual.Callee, Occurrence: actual.Occurrence}, false},
		{"missing occurrence", CallableCreator{Caller: actual.Caller, Callee: actual.Callee, CallSite: actual.CallSite}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.creator.Valid() != test.valid {
				t.Fatal("unexpected creator validity")
			}
			edge := &Edge{}
			test.creator.Apply(edge)
			want := CallableCreator{}
			if test.valid {
				want = test.creator
			}
			if got := CallableCreatorFromEdge(edge); got != want {
				t.Fatalf("creator mismatch: got=%+v want=%+v", got, want)
			}
			test.creator.Apply(nil)
		})
	}
	result := &Edge{Kind: EdgeReturnsTo, From: actual.Callee, Meta: map[string]any{
		MetaReturnsToCall: true, MetaCallerCallable: actual.Caller, MetaCallSiteID: actual.CallSite, MetaOccurrenceID: actual.Occurrence}}
	if got := CallableCreatorFromResult(result); got != actual {
		t.Fatalf("actual producer mismatch: %+v", got)
	}
	delete(result.Meta, MetaReturnsToCall)
	if CallableCreatorFromResult(result).Valid() || CallableCreatorFromResult(nil).Valid() || CallableCreatorFromEdge(nil).Valid() {
		t.Fatal("unowned or absent result acquired creator identity")
	}
	result.Kind = EdgeCalls
	if CallableCreatorFromResult(result).Valid() {
		t.Fatal("non-result relation acquired creator identity")
	}
}
