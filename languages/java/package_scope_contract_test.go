package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJavaPackageScopeStamping keeps declarations scoped without changing locals.
func TestJavaPackageScopeStamping(t *testing.T) {
	typeNode := &basetypes.Node{Kind: basetypes.KindType, Name: "Service"}
	field := &basetypes.Node{Kind: basetypes.KindField, Name: "value", Meta: map[string]any{basetypes.MetaFieldType: "int"}}
	local := &basetypes.Node{Kind: basetypes.KindLocal, Name: "value"}
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{nil, typeNode, field, local}}
	stampScopePkg(result, "")
	if typeNode.Meta != nil {
		t.Fatal("empty package changed declaration scope")
	}
	stampScopePkg(result, "app")
	if typeNode.Meta[basetypes.MetaScopePkg] != "app" || field.Meta[basetypes.MetaScopePkg] != "app" || field.Meta[basetypes.MetaFieldType] != "int" {
		t.Fatalf("package stamp lost declaration evidence: type=%#v field=%#v", typeNode.Meta, field.Meta)
	}
	if local.Meta != nil {
		t.Fatalf("local acquired package scope: %#v", local.Meta)
	}
}
