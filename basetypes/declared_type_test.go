package basetypes

import "testing"

func TestValidateDeclaredTypeRef(t *testing.T) {
	tests := []struct {
		name    string
		ref     DeclaredTypeRef
		wantErr bool
	}{
		{
			name: "explicit unresolved named type",
			ref: DeclaredTypeRef{
				Raw: "User", Target: ToNode{NodeKind: KindType, Name: "User"},
				Classification: UnresolvedTargetClassification(), Shape: DeclaredTypeShapeNamed,
				Annotation: TypeAnnotationExplicit, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}, EmitEdge: true,
			},
		},
		{
			name: "decorated pointer type",
			ref: DeclaredTypeRef{
				Raw: "*User", Target: ToNode{NodeKind: KindType, Name: "User"},
				Classification: UnresolvedTargetClassification(), Shape: DeclaredTypeShapeDecoratedNamed,
				Modifiers: []string{"pointer"}, PointerDepth: 1,
				Annotation: TypeAnnotationExplicit, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}, EmitEdge: true,
			},
		},
		{
			name: "missing annotation",
			ref:  DeclaredTypeRef{Annotation: TypeAnnotationAbsent, Evidence: TypeEvidence{Level: TypeEvidenceUnavailable, Source: TypeEvidenceSourceFallback}, Reason: TypeDecisionMissingAnnotation},
		},
		{
			name: "composite type is suppressed",
			ref:  DeclaredTypeRef{Raw: "A | B", Shape: DeclaredTypeShapeUnion, Annotation: TypeAnnotationComposite, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}, Reason: TypeDecisionCompositeType},
		},
		{
			name: "function endpoint is invalid",
			ref: DeclaredTypeRef{
				Raw: "User", Target: ToNode{NodeKind: KindFunction, Name: "User"},
				Classification: UnresolvedTargetClassification(), Shape: DeclaredTypeShapeNamed,
				Annotation: TypeAnnotationExplicit, Evidence: TypeEvidence{Level: TypeEvidenceDeclared}, EmitEdge: true,
			},
			wantErr: true,
		},
		{
			name: "union cannot emit",
			ref: DeclaredTypeRef{
				Raw: "A | B", Target: ToNode{NodeKind: KindType, Name: "A"},
				Classification: UnresolvedTargetClassification(), Shape: DeclaredTypeShapeUnion,
				Annotation: TypeAnnotationExplicit, Evidence: TypeEvidence{Level: TypeEvidenceDeclared}, EmitEdge: true,
			},
			wantErr: true,
		},
		{
			name: "fallback cannot emit",
			ref: DeclaredTypeRef{
				Raw: "any", Target: ToNode{NodeKind: KindType, Name: "any"},
				Classification: UnresolvedTargetClassification(), Shape: DeclaredTypeShapeNamed,
				Annotation: TypeAnnotationUnresolved, Evidence: TypeEvidence{Level: TypeEvidenceUnavailable}, EmitEdge: true,
			},
			wantErr: true,
		},
		{
			name: "pointer depth requires modifier",
			ref: DeclaredTypeRef{
				Raw: "*User", Target: ToNode{NodeKind: KindType, Name: "User"},
				Classification: UnresolvedTargetClassification(), Shape: DeclaredTypeShapeDecoratedNamed,
				PointerDepth: 1, Annotation: TypeAnnotationExplicit,
				Evidence: TypeEvidence{Level: TypeEvidenceDeclared}, EmitEdge: true,
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateDeclaredTypeRef(test.ref)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateDeclaredTypeRef() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
