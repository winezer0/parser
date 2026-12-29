package basetypes

import (
	"reflect"
	"testing"
)

// TestSystemCallableMetadata preserves both owned immutable contracts and isolates map mutations.
func TestSystemCallableMetadata(t *testing.T) {
	meta := map[string]any{MetaCallableAvailability: `{"since":"11"}`, MetaCallableSignatures: `[{"arity":{"min":1,"max":1}}]`, "private": true}
	want := map[string]any{MetaCallableAvailability: meta[MetaCallableAvailability], MetaCallableSignatures: meta[MetaCallableSignatures]}
	got := SystemCallableMetadata(meta)
	if !reflect.DeepEqual(want, got) {
		t.Fatal(got)
	}
	got[MetaCallableSignatures] = "changed"
	if meta[MetaCallableSignatures] != want[MetaCallableSignatures] {
		t.Fatal("metadata alias")
	}
	for _, invalid := range []map[string]any{nil, {MetaCallableAvailability: "", MetaCallableSignatures: 2}} {
		if SystemCallableMetadata(invalid) != nil {
			t.Fatal("invalid metadata retained")
		}
	}
}
