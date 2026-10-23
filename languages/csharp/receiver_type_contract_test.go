package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpFlowReceiverTypes consumes casts, fields, and known method returns without guessing missing declarations.
func TestCSharpFlowReceiverTypes(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{"input", "Box"}, {"this", "Owner"}, {"base", "Owner"}, {"unknown", ""},
		{"input.Field", "Item"}, {"input.Missing", ""}, {"input.Build()", "Item"},
		{"input.Absent()", ""}, {"Build()", "Item"}, {"Absent()", ""},
		{"new Item()", "Item"}, {"(Item)input", "Item"}, {"input as Item", "Item"}, {"42", ""},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			ret, src := csharpContractSyntax(t, "class Test { object Run(){return "+tc.expr+";} }", "return_statement")
			walker := csFlowWalker{src: src, scope: newCSFlowScope(), ownerReceiver: "Owner",
				fieldIndex:      csharpFieldInfoIndex{"Box::Field": {id: "field", fieldType: "Item"}},
				methodInfoIndex: csharpMethodInfoIndex{"Box::Build": {returnType: "Item"}, "Owner::Build": {returnType: "Item"}}}
			walker.scope.types["input"] = "Box"
			value := ret.NamedChild(0)
			if tc.expr == "this" || tc.expr == "base" {
				value = ret.Child(1)
			}
			if got := walker.resolveExprType(value); got != tc.want {
				t.Errorf("type=%q want=%q", got, tc.want)
			}
		})
	}
}

// TestCSharpRawFieldIndexPreservesEvidence checks the pre-index fallback used during extraction.
func TestCSharpRawFieldIndexPreservesEvidence(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "field", Kind: basetypes.KindField, Name: "Value", Meta: map[string]any{basetypes.MetaReceiver: "Box", basetypes.MetaFieldType: "Item?", basetypes.MetaIsStatic: true}},
		{ID: "method", Kind: basetypes.KindMethod, Name: "Other"},
		{ID: "missing", Kind: basetypes.KindField, Name: "Orphan"},
	}}
	index := buildCSharpFieldInfoIndex(result)
	want := csharpFieldInfo{id: "field", fieldType: "Item", isStatic: true}
	if len(index) != 1 || index["Box::Value"] != want {
		t.Fatalf("field index=%v want=%v", index, want)
	}
}

// TestCSharpConflictingFieldIndex rejects collisions through either construction path.
func TestCSharpConflictingFieldIndex(t *testing.T) {
	for _, indexed := range []bool{false, true} {
		for _, reverse := range []bool{false, true} {
			first := &basetypes.Node{ID: "first", Kind: basetypes.KindField, Name: "Value", Meta: map[string]any{basetypes.MetaReceiver: "Box", basetypes.MetaFieldType: "Item"}}
			second := &basetypes.Node{ID: "second", Kind: basetypes.KindField, Name: "Value", Meta: map[string]any{basetypes.MetaReceiver: "Box", basetypes.MetaFieldType: "Other"}}
			nodes := []*basetypes.Node{first, first, second, first}
			if reverse {
				nodes = []*basetypes.Node{second, first, first, second}
			}
			result := &basetypes.ExtractionResult{Nodes: nodes}
			if indexed {
				result.FileFactIndex = basetypes.BuildFileFactIndex(result)
			}
			fields := buildCSharpFieldInfoIndex(result)
			if got := fields["Box::Value"]; got != (csharpFieldInfo{}) {
				t.Fatalf("indexed=%v reverse=%v selected conflicting field: %+v", indexed, reverse, got)
			}
			ret, src := csharpContractSyntax(t, "class Test { object Run(){return input.Value.Next;} }", "return_statement")
			walker := csFlowWalker{src: src, scope: newCSFlowScope(), fieldIndex: fields}
			walker.scope.types["input"] = "Box"
			if got := walker.resolveExprType(ret.NamedChild(0)); got != "" {
				t.Fatalf("ambiguous member chain type=%q", got)
			}
		}
	}
}
