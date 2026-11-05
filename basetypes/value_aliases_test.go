package basetypes

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestValuePossibleObjects preserves detached identities across JSON and scope rewriting.
func TestValuePossibleObjects(t *testing.T) {
	for _, raw := range []any{[]string{"first", "second"}, []any{"first", nil, 3, "", "second"}} {
		meta := map[string]any{MetaValuePossibleObjects: raw}
		encoded, err := json.Marshal(meta)
		if err != nil {
			t.Fatal(err)
		}
		var reopened map[string]any
		if err := json.Unmarshal(encoded, &reopened); err != nil {
			t.Fatal(err)
		}
		RewriteValueBindingReferences(reopened, func(identity string) string { return "scoped:" + identity })
		if got := ValuePossibleObjects(reopened); !reflect.DeepEqual(got, []string{"scoped:first", "scoped:second"}) {
			t.Fatalf("persisted aliases=%v", got)
		}
		objects := ValuePossibleObjects(meta)
		objects[0] = "changed"
		if ValuePossibleObjects(meta)[0] != "first" {
			t.Fatal("decoded aliases retain caller ownership")
		}
	}
	if ValuePossibleObjects(nil) != nil || ValuePossibleObjects(map[string]any{MetaValuePossibleObjects: 3}) != nil {
		t.Fatal("invalid alias evidence created identities")
	}
}
