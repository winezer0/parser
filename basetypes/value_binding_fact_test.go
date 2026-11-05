package basetypes

import (
	"reflect"
	"testing"
)

// TestValueKeyFromIdentity keeps exact empty keys and rejects malformed identities.
func TestValueKeyFromIdentity(t *testing.T) {
	for _, key := range []ValueKey{{Kind: ValueKeyString}, {Kind: ValueKeyString, Value: "quoted:\""}, {Kind: ValueKeyInteger, Value: "12"}} {
		if got := ValueKeyFromIdentity(key.Identity()); got != key {
			t.Fatalf("key=%+v want=%+v", got, key)
		}
	}
	for _, invalid := range []string{"", "unknown:\"x\"", "string:unquoted"} {
		if got := ValueKeyFromIdentity(invalid); got != (ValueKey{}) {
			t.Fatalf("accepted invalid identity %q", invalid)
		}
	}
}

// TestValueBindingFactRoundTrip keeps proof and location semantics through compact resolver facts.
func TestValueBindingFactRoundTrip(t *testing.T) {
	for _, candidate := range []bool{false, true} {
		binding := ValueBinding{ObjectID: "object", OwnerID: "owner", Key: ValueKey{Kind: ValueKeyString, Value: ""}, Access: ValueAccessRead, Candidate: candidate}
		if candidate {
			binding.Assumption = ValueAssumptionUnknownKey
		}
		edge := &Edge{Kind: EdgeValueFlow, From: "source", To: "target", Meta: binding.Metadata()}
		edge.Meta[MetaCallReceiverValues] = []string{"actual-receiver"}
		edge.Meta[MetaAsyncCallbackInvocation] = true
		edge.Meta[MetaAsyncCallbackTarget] = "actual-callback"
		got := CloneDataflowFact(DataflowFactFromEdge(edge)).ToEdge("source")
		if !reflect.DeepEqual(got.Meta, edge.Meta) {
			t.Fatalf("metadata round trip: got=%#v want=%#v", got.Meta, edge.Meta)
		}
	}
}
