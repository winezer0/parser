package basetypes

import "testing"

func TestValidateTypeSlotFact(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fact TypeSlotFact
		ok   bool
	}{
		{name: "missing annotation", fact: TypeSlotFact{Role: TypeCandidateParameter, Annotation: TypeAnnotationAbsent, Evidence: TypeEvidence{Level: TypeEvidenceUnavailable, Source: TypeEvidenceSourceFallback}, Reason: TypeDecisionMissingAnnotation}, ok: true},
		{name: "unknown role", fact: TypeSlotFact{Role: "unknown", Annotation: TypeAnnotationAbsent, Evidence: TypeEvidence{Level: TypeEvidenceUnavailable, Source: TypeEvidenceSourceFallback}, Reason: TypeDecisionMissingAnnotation}, ok: false},
		{name: "unbounded generic", fact: TypeSlotFact{Role: TypeCandidateParameter, Annotation: TypeAnnotationAbsent, Evidence: TypeEvidence{Level: TypeEvidenceUnavailable, Source: TypeEvidenceSourceFallback}, Reason: TypeDecisionUnboundedGeneric}, ok: true},
		{name: "composite", fact: TypeSlotFact{Role: TypeCandidateReturn, Raw: "A | B", Annotation: TypeAnnotationComposite, Shape: DeclaredTypeShapeUnion, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}, Reason: TypeDecisionCompositeType}, ok: true},
		{name: "missing source", fact: TypeSlotFact{Role: TypeCandidateValue, Annotation: TypeAnnotationAbsent, Evidence: TypeEvidence{Level: TypeEvidenceUnavailable}, Reason: TypeDecisionMissingAnnotation}, ok: false},
		{name: "missing reason", fact: TypeSlotFact{Role: TypeCandidateValue, Annotation: TypeAnnotationAbsent, Evidence: TypeEvidence{Level: TypeEvidenceUnavailable, Source: TypeEvidenceSourceFallback}}, ok: false},
		{name: "annotated without raw", fact: TypeSlotFact{Role: TypeCandidateValue, Annotation: TypeAnnotationUnresolved, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}, Reason: TypeDecisionParseFailure}, ok: false},
		{name: "absent with declaration source", fact: TypeSlotFact{Role: TypeCandidateValue, Annotation: TypeAnnotationAbsent, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}, Reason: TypeDecisionMissingAnnotation}, ok: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateTypeSlotFact(test.fact)
			if (err == nil) != test.ok {
				t.Fatalf("ValidateTypeSlotFact() error = %v, want valid %v", err, test.ok)
			}
		})
	}
}
