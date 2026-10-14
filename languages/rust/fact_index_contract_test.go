package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustFactLookupsMatchIndexedAndFallbackResults verifies structural lookup consistency.
func TestRustFactLookupsMatchIndexedAndFallbackResults(t *testing.T) {
	arity := basetypes.ExactArity(2)
	method := &basetypes.Node{
		ID:       "method",
		Kind:     basetypes.KindMethod,
		Name:     "update",
		ArgCount: basetypes.ArityPtr(arity),
		Meta:     map[string]any{basetypes.MetaReceiver: "Record"},
	}
	field := &basetypes.Node{ID: "field", Kind: basetypes.KindField, Name: "value", TypeName: "Record", Meta: map[string]any{basetypes.MetaReceiver: "Record"}}
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{method, field}}
	handler := NewRustHandler()
	if got := rsCallerReceiverLookup(method.ID, result); got != "Record" {
		t.Fatalf("fallback receiver=%q", got)
	}
	if got := rustMethodArgCount(result, method.ID); got == nil || !got.IsExact() || got.Min != 2 {
		t.Fatalf("fallback arity=%v", got)
	}
	if got := handler.findRustFieldNodeID(result, "Record", "value"); got != field.ID {
		t.Fatalf("fallback field=%q", got)
	}
	result.FileFactIndex = basetypes.BuildFileFactIndex(result)
	if got := rsCallerReceiverLookup(method.ID, result); got != "Record" {
		t.Fatalf("indexed receiver=%q", got)
	}
	if got := rustMethodArgCount(result, method.ID); got == nil || !got.IsExact() || got.Min != 2 {
		t.Fatalf("indexed arity=%v", got)
	}
	if got := handler.findRustFieldNodeID(result, "Record", "value"); got != field.ID {
		t.Fatalf("indexed field=%q", got)
	}
	if got := rsCallerReceiverLookup("missing", result); got != "" {
		t.Fatalf("missing receiver=%q", got)
	}
	if got := rustMethodArgCount(result, "missing"); got != nil {
		t.Fatalf("missing arity=%v", got)
	}
	if got := handler.findRustFieldNodeID(result, "Record", "missing"); got != "" {
		t.Fatalf("missing field=%q", got)
	}
}

// TestRustCallerReceiverLookupRejectsAbsentOrMalformedFacts preserves unresolved ownership.
func TestRustCallerReceiverLookupRejectsAbsentOrMalformedFacts(t *testing.T) {
	if got := rsCallerReceiverLookup("missing", nil); got != "" {
		t.Fatalf("nil result receiver=%q", got)
	}
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		nil,
		{ID: "missing-meta", Kind: basetypes.KindMethod},
		{ID: "invalid-meta", Kind: basetypes.KindMethod, Meta: map[string]any{basetypes.MetaReceiver: 1}},
	}}
	for _, id := range []string{"missing-meta", "invalid-meta", "unknown"} {
		if got := rsCallerReceiverLookup(id, result); got != "" {
			t.Fatalf("receiver for %s=%q", id, got)
		}
	}
}
