package declare

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestEmitDeclaredTypeEdge(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "sample.go", FileID: "sample.go", Language: basetypes.LanguageGo, Result: result})
	position := 0
	functionID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "load", FilePath: "sample.go",
		StartLine: 3, Language: basetypes.LanguageGo, IsResolved: true,
	}.ToNodeID()
	ref := basetypes.DeclaredTypeRef{
		Raw: "*User", Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: "User", Language: basetypes.LanguageGo},
		Classification: basetypes.UnresolvedTargetClassification(), Shape: basetypes.DeclaredTypeShapeDecoratedNamed,
		Modifiers: []string{"pointer", "pointer"}, PointerDepth: 1,
		Annotation: basetypes.TypeAnnotationExplicit, Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared},
		EmitEdge: true, Reason: basetypes.TypeDecisionUnresolvedTarget,
	}

	edge, err := EmitDeclaredTypeEdge(em, DeclaredTypeEdgeSpec{
		From: functionID, Kind: basetypes.EdgeReturns, Ref: ref,
		Line: 3, ReturnPosition: &position, Origin: basetypes.OriginASTInferred,
	})
	if err != nil {
		t.Fatal(err)
	}
	if edge == nil || len(result.Edges) != 1 || result.Edges[0] != edge {
		t.Fatalf("emitted edge = %#v, result = %#v", edge, result.Edges)
	}
	want := map[string]any{
		basetypes.MetaDeclaredType:        "*User",
		basetypes.MetaTypeShape:           "decorated_named",
		basetypes.MetaTypeModifier:        "pointer",
		basetypes.MetaPointerDepth:        1,
		basetypes.MetaTypeAnnotationState: "explicit",
		basetypes.MetaTypeEvidence:        "declared",
		basetypes.MetaTypeDecisionReason:  "unresolved_target",
		basetypes.MetaReturnPosition:      0,
	}
	for key, value := range want {
		if edge.Meta[key] != value {
			t.Fatalf("metadata %s = %#v, want %#v", key, edge.Meta[key], value)
		}
	}
}

// TestEmitDeclaredTypeEdgeWithNativeEndpoints resolves opaque IDs through extracted declarations.
func TestEmitDeclaredTypeEdgeWithNativeEndpoints(t *testing.T) {
	param := &basetypes.Node{Kind: basetypes.KindParam, Name: "value", FilePath: "sample.go", StartLine: 3}
	param.ID = param.IdentityTarget().NativeNodeID()
	declaredType := &basetypes.Node{Kind: basetypes.KindType, Name: "Config", FilePath: "sample.go", StartLine: 1}
	declaredType.ID = declaredType.IdentityTarget().NativeNodeID()
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{param, declaredType}}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "sample.go", Language: basetypes.LanguageGo, Result: result})
	ref := basetypes.DeclaredTypeRef{
		Raw: "Config", Target: declaredType.IdentityTarget(), Shape: basetypes.DeclaredTypeShapeNamed,
		Classification: basetypes.TargetClassification{State: basetypes.ResolutionResolved},
		Annotation:     basetypes.TypeAnnotationExplicit, Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared},
		EmitEdge: true,
	}
	edge, err := EmitDeclaredTypeEdge(em, DeclaredTypeEdgeSpec{From: param.ID, Kind: basetypes.EdgeTypedAs, Ref: ref})
	if err != nil {
		t.Fatal(err)
	}
	if edge.From != param.ID || edge.To != declaredType.ID {
		t.Fatalf("typed_as = %q -> %q, want %q -> %q", edge.From, edge.To, param.ID, declaredType.ID)
	}
}

func TestEmitDeclaredTypeEdgeSuppressesAbsentAnnotation(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "sample.js", FileID: "sample.js", Language: basetypes.LanguageJavaScript, Result: result})
	param := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindParam, Name: "value", FilePath: "sample.js", StartLine: 1, Language: basetypes.LanguageJavaScript})
	result.AddNode(param)
	ref := basetypes.DeclaredTypeRef{
		Annotation: basetypes.TypeAnnotationAbsent,
		Evidence:   basetypes.TypeEvidence{Level: basetypes.TypeEvidenceUnavailable, Source: basetypes.TypeEvidenceSourceFallback},
		Reason:     basetypes.TypeDecisionMissingAnnotation,
	}

	edge, err := EmitDeclaredTypeEdge(em, DeclaredTypeEdgeSpec{From: param.ID, Kind: basetypes.EdgeTypedAs, Ref: ref})
	if err != nil {
		t.Fatal(err)
	}
	if edge != nil || len(result.Edges) != 0 {
		t.Fatalf("suppressed declaration emitted edge: %#v", edge)
	}
	slots, ok := param.Meta[basetypes.MetaTypeSlots].([]basetypes.TypeSlotFact)
	if !ok || len(slots) != 1 || slots[0].Annotation != basetypes.TypeAnnotationAbsent {
		t.Fatalf("suppressed declaration slot = %#v", param.Meta[basetypes.MetaTypeSlots])
	}
}

func TestEmitDeclaredTypeEdgeRejectsInvalidKind(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "sample.go", FileID: "sample.go", Language: basetypes.LanguageGo, Result: result})
	ref := basetypes.DeclaredTypeRef{Annotation: basetypes.TypeAnnotationAbsent, Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceUnavailable, Source: basetypes.TypeEvidenceSourceFallback}, Reason: basetypes.TypeDecisionMissingAnnotation}
	if _, err := EmitDeclaredTypeEdge(em, DeclaredTypeEdgeSpec{From: "node-id", Kind: basetypes.EdgeCalls, Ref: ref}); err == nil {
		t.Fatal("expected invalid edge kind error")
	}
}

func TestMustEmitDeclaredTypeEdgePanicsOnContractViolation(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected contract violation panic")
		}
	}()
	MustEmitDeclaredTypeEdge(nil, DeclaredTypeEdgeSpec{})
}

func TestEmitDeclaredTypeReferencesDeduplicatesNames(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "sample.ts", FileID: "sample.ts", Language: basetypes.LanguageTypeScript, Result: result})
	functionID := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "load", FilePath: "sample.ts", StartLine: 1, Language: basetypes.LanguageTypeScript, IsResolved: true}.ToNodeID()

	edges, err := EmitDeclaredTypeReferences(em, DeclaredTypeReferenceSpec{
		From: functionID, Names: []string{"A", "B", "A"}, Raw: "A | B", Language: basetypes.LanguageTypeScript,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(edges) != 2 || len(result.Edges) != 2 {
		t.Fatalf("references = %d, want 2", len(edges))
	}
	for _, edge := range edges {
		if edge.Kind != basetypes.EdgeReferences || edge.Meta[basetypes.MetaRefContext] != basetypes.RefContextType {
			t.Fatalf("unexpected composite reference: %#v", edge)
		}
	}
}
