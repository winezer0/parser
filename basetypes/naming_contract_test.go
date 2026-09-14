package basetypes

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestGraphNamingContract verifies that relation kind and call boundary use distinct JSON fields.
func TestGraphNamingContract(t *testing.T) {
	tests := []struct {
		name  string
		typ   reflect.Type
		field string
		json  string
	}{
		{name: "node call boundary", typ: reflect.TypeOf(Node{}), field: "CallBoundaryKind", json: "call_boundary_kind"},
		{name: "node access scopes", typ: reflect.TypeOf(Node{}), field: "AccessScopes", json: "access_scopes"},
		{name: "node access scope state", typ: reflect.TypeOf(Node{}), field: "AccessScopeState", json: "access_scope_state"},
		{name: "edge call boundary", typ: reflect.TypeOf(Edge{}), field: "CallBoundaryKind", json: "call_boundary_kind"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			field, ok := test.typ.FieldByName(test.field)
			if !ok {
				t.Fatalf("field %q is missing", test.field)
			}
			if got := field.Tag.Get("json"); got != test.json+",omitempty" {
				t.Fatalf("json tag = %q, want %q", got, test.json+",omitempty")
			}
		})
	}

	raw, err := json.Marshal(Edge{Kind: EdgeCalls, CallBoundaryKind: CallBoundaryHTTP})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if payload["kind"] != string(EdgeCalls) || payload["call_boundary_kind"] == nil {
		t.Fatalf("edge JSON = %s", raw)
	}
	if _, ok := payload["boundary_kind"]; ok {
		t.Fatalf("legacy boundary_kind is present: %s", raw)
	}
}
