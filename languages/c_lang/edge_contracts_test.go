package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestCHandlerLifecycleAndCapabilities checks the handler's public contract.
func TestCHandlerLifecycleAndCapabilities(t *testing.T) {
	h := NewCHandler()
	caps := h.Capabilities()
	for _, want := range []basetypes.Capability{basetypes.CapabilityDynamicDispatch, basetypes.CapabilityTypeInference, basetypes.CapabilityBaseValueFlow} {
		found := false
		for _, got := range caps {
			if got == want {
				found = true
			}
		}
		if !found {
			t.Errorf("missing capability %q", want)
		}
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if err := (*CHandler)(nil).Close(); err != nil {
		t.Fatal(err)
	}
}

// TestCOptionalSyntaxGuards verifies incomplete syntax cannot manufacture semantic facts.
func TestCOptionalSyntaxGuards(t *testing.T) {
	if got, ok := cConstLiteralValue(nil, nil); ok || got != "" {
		t.Errorf("nil literal = %q, %v", got, ok)
	}
	if cCallArgCount(nil) != nil || cFindParameterList(nil) != nil || cParameterIsVoid(nil, nil) || cDeclIsConst(nil, nil) {
		t.Error("nil call or parameter produced a fact")
	}
	if cFindFunctionBody(nil) != nil {
		t.Error("nil function produced an owner")
	}
	if cBuildDeclarationContext(nil, nil) == nil || (&cDeclarationContext{}).resolve("", "x", nil) != nil {
		t.Error("empty lexical index did not remain empty")
	}
	if cDeclaredTypeText(nil, nil, nil, "x", nil) != "" || cDeclaratorWithoutName(nil, nil) != "" || cDeclaratorIdentifier(nil) != nil || cExtractDeclType(nil, nil) != "" || cExtractDeclaratorName(nil, nil) != "" {
		t.Error("nil declarator produced a type or name")
	}
	if cParameterTypeText(nil, nil) != "" || cReturnType(nil, nil) != "" || findCParameterList(nil) != nil || cExtractFuncParamName(nil, nil) != "" || cDeclaratorName(nil, nil) != "" {
		t.Error("nil signature produced metadata")
	}
	if cCallTargetName(nil, nil) != "" || cCastValue(nil) != nil || cIsFieldExprWrite(nil) || (&CHandler{}).cResolveReceiver("x", "f", nil, nil) != "" || cOwnerAtNode(nil, nil) != "" {
		t.Error("nil expression produced a target")
	}
	if (&CHandler{}).cResolveFieldID("A", "x", nil) != "" || emitCDynamicCall(nil, cDeferredCall{}, "", nil) {
		t.Error("nil result or call produced an edge")
	}
	w := &cFlowWalker{}
	if w.exprSources(nil) != nil || w.simpleExprSources(nil) != nil {
		t.Error("nil expression produced sources")
	}
	w.emitCValueFlow("", "", 1, 0)
	if got := dedupeCStrings([]string{"", "a", "a", "b"}); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("deduped sources = %v", got)
	}
}

// TestCFieldFallbackLookup resolves fields without an optional fact index.
func TestCFieldFallbackLookup(t *testing.T) {
	h := &CHandler{}
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{Kind: basetypes.KindField, Name: "x", ID: "field-a", Meta: map[string]any{basetypes.MetaReceiver: "A"}},
		{Kind: basetypes.KindField, Name: "x", ID: "field-b", Meta: map[string]any{basetypes.MetaReceiver: "B"}},
	}}
	if got := h.cResolveFieldID("B", "x", result); got != "field-b" {
		t.Errorf("B.x = %q", got)
	}
	if got := h.cResolveFieldID("C", "x", result); got != "" {
		t.Errorf("C.x = %q", got)
	}
}

// TestCParameterFallbackLookup requires a matching parameter-to-owner edge.
func TestCParameterFallbackLookup(t *testing.T) {
	if got := findCParamIDByDeclaration(nil, "1:5", "run"); got != "" {
		t.Errorf("nil emitter returned %q", got)
	}
	em := &tsemitter.NodeEmitter{Result: &basetypes.ExtractionResult{
		Nodes: []*basetypes.Node{
			{Kind: basetypes.KindLocal, Name: "value", ID: "local"},
			{Kind: basetypes.KindParam, Name: "other", ID: "other"},
			{Kind: basetypes.KindParam, Name: "value", ID: "param", Meta: map[string]any{basetypes.MetaLexicalDeclaration: "1:5"}},
		},
		Edges: []*basetypes.Edge{
			{Kind: basetypes.EdgeParamOf, From: "param", To: "different"},
			{Kind: basetypes.EdgeParamOf, From: "param", To: "run"},
		},
	}}
	if got := findCParamIDByDeclaration(em, "1:5", "run"); got != "param" {
		t.Errorf("matching parameter = %q", got)
	}
	if got := findCParamIDByDeclaration(em, "1:5", "missing"); got != "" {
		t.Errorf("unowned parameter = %q", got)
	}
}
