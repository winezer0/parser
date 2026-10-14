package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpUnrelatedSyntaxHasNoMemberEvidence prevents recovery nodes from being treated as member accesses.
func TestCSharpUnrelatedSyntaxHasNoMemberEvidence(t *testing.T) {
	for _, tc := range []struct{ source, kind string }{
		{"class C {}", "compilation_unit"}, {"class C {}", "class_declaration"},
		{"class C { void Run(){ 42; } }", "integer_literal"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			node, src := csharpContractSyntax(t, tc.source, tc.kind)
			if csharpIsReadableMemberAccess(node) || csharpIsWritableMemberAccess(node, src) || csharpIsReadableConditionalAccess(node) {
				t.Fatal("nonmember syntax produced an access")
			}
			if receiver, name := csharpCallMemberParts(node); receiver != nil || name != nil {
				t.Fatal("nonmember syntax produced call parts")
			}
			if receiver, name := csharpConditionalMemberParts(node); receiver != nil || name != nil {
				t.Fatal("nonconditional syntax produced access parts")
			}
			if csharpCallQualifierFallback(node, "C", nil) != "" {
				t.Fatal("noncall syntax produced a qualifier")
			}
			if extractMemberName(node, src) != "" {
				t.Fatal("nonmember syntax produced a member name")
			}
			if inferCSharpMemberAccessType(node, src, "", &basetypes.ExtractionResult{}, nil, nil, nil, nil) != "" {
				t.Fatal("nonmember syntax produced a type")
			}
			if inferCSharpInvocationReturnType(node, src, "", &basetypes.ExtractionResult{}, nil, nil, nil) != "" {
				t.Fatal("noncall syntax produced a return type")
			}
			if name, typ := inferCSharpLocalType(node, src, "", &basetypes.ExtractionResult{}, nil, nil, nil); name != "" || typ != "" {
				t.Fatal("nonlocal syntax produced declaration evidence")
			}
		})
	}
}

// TestCSharpMissingDeclarationEvidence stays empty for a compilation unit without declarations.
func TestCSharpMissingDeclarationEvidence(t *testing.T) {
	node, src := csharpContractSyntax(t, "// no declarations", "compilation_unit")
	if extractCSharpAttrName(node, src) != "" || extractCSharpClassName(node, src) != "" || extractCSharpMethodName(node, src) != "" || csharpContainerName(node, src) != "" {
		t.Fatal("invented declaration name")
	}
	if csParamTypeName(node, src) != "" || firstCSharpIdentifier(node) != nil || findEnclosingCSharpContainerNode(node) != nil {
		t.Fatal("invented declaration type or owner")
	}
	if csharpMethodOwner(node, nil, map[string]int{}, src) != "" || csharpEnclosingCallable(node) != nil {
		t.Fatal("invented callable owner")
	}
	if buildCSharpDeferredCall(node, src).name != "" {
		t.Fatal("invented call")
	}
	if got := declarationHeader("public"); got != "public" {
		t.Fatalf("partial header=%q", got)
	}
	if csharpOwnerIDAtByte(1, nil) != "" || csharpOwnerIDAtByte(1, csharpFunctionBodyIndex{}) != "" {
		t.Fatal("invented callable owner")
	}
}
