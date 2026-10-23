package cpp

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
	"testing"
)

// TestCppValueTypeEvidence requires exact lexical authority for receiver inference.
func TestCppValueTypeEvidence(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{"receiver", "Box"}, {"unknown", ""}, {"Box", ""},
		{"(receiver)", "Box"}, {"*pointer", "Box"}, {"new Box", "Box"},
		{"Box()", "Box"}, {"copy", "Box"}, {"alias", "Box"}, {"scalar", "unsigned long"},
		{"dependent", ""}, {"derived", ""},
		{"receiver.field", "int"}, {"receiver.make()", "Item"},
		{"receiver.missing()", ""}, {"unknown.make()", ""}, {"factory()", ""}, {"42", ""},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			source := "struct Box { int field; Item make(); }; using Alias=Box;struct Derived:Box{}; void run(Box& receiver,Box* pointer,Alias alias,unsigned long scalar,Wrapper<int> dependent,Derived derived) { auto copy=receiver; auto result = " + tc.expr + "; }"
			body, src := cppContractSyntax(t, source, "compound_statement")
			var decl *sitter.Node
			walkCppNodes(body, func(node *sitter.Node) bool {
				if node.Type() == "init_declarator" && node.ChildByFieldName("declarator").Content(src) == "result" {
					decl = node
					return false
				}
				return true
			})
			result, err := NewCppExtractor().Extract("evidence.cpp", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			root := decl
			for root.Parent() != nil {
				root = root.Parent()
			}
			context := newCppDeclarationContext(root, src, result)
			if got := context.valueType(decl.ChildByFieldName("value"), 0); got != tc.want {
				t.Fatalf("type=%q want=%q", got, tc.want)
			}
		})
	}
}

// TestCppProjectionRejectsMissingEvidence keeps malformed projections and recursive aliases conservative.
func TestCppProjectionRejectsMissingEvidence(t *testing.T) {
	context := newCppDeclarationContext(nil, nil, &basetypes.ExtractionResult{})
	if context.lookup(nil, "value", "").State != basetypes.LexicalUnknown {
		t.Fatal("missing query became known")
	}
	for _, selected := range []basetypes.LexicalLookup{{State: basetypes.LexicalUnknown}, {State: basetypes.LexicalBound, Binding: basetypes.LexicalBindingFact{Declaration: basetypes.LexicalPosition{Line: 99, Column: 1}}}} {
		if context.selectedType(selected, 0) != "" || context.selectedType(selected, 13) != "" {
			t.Fatal("missing declaration supplied a type")
		}
	}
	if context.typeReference(nil, 0) != "" || context.valueType(nil, 0) != "" || context.graphDeclarationType("missing", 0) != "" || context.graphDeclarationType("missing", 13) != "" {
		t.Fatal("missing syntax supplied a type")
	}
}

// TestCppCaptureTypeProjection follows selected capture tokens and declarator initializers.
func TestCppCaptureTypeProjection(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`struct Box{};void run(Box original){auto work=[original](){auto result=original;};}`, "Box"},
		{`struct Box{};void run(Box original){auto work=[copy=original](){auto result=copy;};}`, "Box"},
		{`struct Box{};void run(Box original){auto copy=new Box;auto result=copy;}`, "Box"},
		{`struct Box{};void run(){int Box=1;struct Box* value=nullptr;auto result=value;}`, "Box"},
		{`void run(){auto work=[](auto value){auto result=value;};}`, ""},
		{`struct Box{};void run(){int Box=1;auto result=new Box;}`, ""},
	} {
		t.Run(tc.source, func(t *testing.T) {
			root, src := cppContractSyntax(t, tc.source, "translation_unit")
			result, err := NewCppExtractor().Extract("projection.cpp", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			context := newCppDeclarationContext(root, src, result)
			var expression *sitter.Node
			walkCppNodes(root, func(node *sitter.Node) bool {
				if node.Type() == "init_declarator" && node.ChildByFieldName("declarator").Content(src) == "result" {
					expression = node.ChildByFieldName("value")
					return false
				}
				return true
			})
			if got := context.valueType(expression, 0); got != tc.want {
				t.Fatalf("type=%q want=%q", got, tc.want)
			}
			if context.valueType(expression, 13) != "" || context.typeReference(expression, 13) != "" {
				t.Fatal("recursive projection exceeded limit")
			}
		})
	}
}

// TestCppFlowReceiverEvidence rejects absent declaration authority.
func TestCppFlowReceiverEvidence(t *testing.T) {
	decl, _ := cppContractSyntax(t, "auto result = receiver;", "init_declarator")
	walker := cppFlowWalker{}
	if got := walker.resolveExprType(decl.ChildByFieldName("value")); got != "" {
		t.Fatalf("type=%q", got)
	}
}
