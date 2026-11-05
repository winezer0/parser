package basetypes

import (
	"reflect"
	"testing"
)

// TestValueBindingMetadata distinguishes empty exact keys and carries explicit uncertainty.
func TestValueBindingMetadata(t *testing.T) {
	binding := ValueBinding{ObjectID: "object", OwnerID: "owner", Key: ValueKey{Kind: ValueKeyString}, Access: ValueAccessRead}
	want := map[string]any{MetaMemoryLocation: "object", MetaCallerCallable: "owner", MetaValueAccess: ValueAccessRead, MetaValueProof: ValueProofVerified, MetaContainerKey: "string:\"\"", MetaContainerKeyState: ValueKeyKnown}
	if got := binding.Metadata(); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	binding.Key = ValueKey{}
	binding.Candidate = true
	binding.Assumption = ValueAssumptionUnknownKey
	want[MetaContainerKey] = ""
	want[MetaContainerKeyState] = ValueKeyUnknown
	want[MetaCandidate] = true
	want[MetaValueProof] = ValueProofCandidate
	want[MetaValueAssumption] = ValueAssumptionUnknownKey
	if got := binding.Metadata(); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	binding.Field = "field"
	meta := binding.Metadata()
	if _, ok := meta[MetaContainerKey]; ok || meta[MetaFieldPath] != "field" {
		t.Fatal(meta)
	}
	if (ValueKey{Kind: ValueKeyInteger, Value: "1"}).Identity() == (ValueKey{Kind: ValueKeyString, Value: "1"}).Identity() {
		t.Fatal("typed keys collapsed")
	}
	for _, test := range []struct {
		edge *Edge
		want bool
	}{{nil, false}, {&Edge{}, false}, {&Edge{Meta: map[string]any{MetaCandidate: true}}, true}, {&Edge{Meta: map[string]any{MetaValueProof: ValueProofCandidate}}, true}, {&Edge{Meta: map[string]any{MetaValueProof: ValueProofVerified}}, false}} {
		if got := IsCandidateValueEdge(test.edge); got != test.want {
			t.Fatalf("got=%v want=%v", got, test.want)
		}
	}
}
