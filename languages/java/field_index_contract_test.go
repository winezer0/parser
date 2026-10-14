package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaFieldIndexesWithoutFactIndex preserves direct-stage lookup behavior.
func TestJavaFieldIndexesWithoutFactIndex(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "field", Kind: basetypes.KindField, Name: "value", Meta: map[string]any{basetypes.MetaReceiver: "Box", basetypes.MetaFieldType: "String"}},
		{ID: "constant", Kind: basetypes.KindConstant, Name: "LIMIT", Meta: map[string]any{basetypes.MetaReceiver: "Box", basetypes.MetaFieldType: "int"}},
		{ID: "other", Kind: basetypes.KindField, Name: "value", Meta: map[string]any{}},
		{ID: "method", Kind: basetypes.KindMethod, Name: "run", Meta: map[string]any{basetypes.MetaReceiver: "Box"}},
	}}
	handler := NewJavaHandler()
	fields := handler.buildJavaFieldIndex(result)
	if len(fields) != 1 || fields["Box::value"] != "field" {
		t.Fatalf("field identities = %#v", fields)
	}
	info := handler.buildJavaFieldInfoIndex(result)
	if len(info) != 2 || info["Box::value"].id != "field" || info["Box::value"].fieldType != "String" || info["Box::LIMIT"].fieldType != "int" {
		t.Fatalf("field type evidence = %#v", info)
	}
	if got := handler.resolveJavaOwnerReceiver(result, "method"); got != "Box" {
		t.Fatalf("method receiver = %q", got)
	}
	if got := handler.resolveJavaOwnerReceiver(result, "other"); got != "" {
		t.Fatalf("untyped receiver = %q", got)
	}
}
