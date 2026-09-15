package basetypes

import "testing"

func TestIsValidTypeCandidateRole(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		role TypeCandidateRole
		want bool
	}{
		{TypeCandidateValue, true},
		{TypeCandidateReturn, true},
		{TypeCandidateReceiver, true},
		{TypeCandidateParameter, true},
		{"", false},
		{"unknown", false},
	} {
		if got := IsValidTypeCandidateRole(test.role); got != test.want {
			t.Errorf("IsValidTypeCandidateRole(%q) = %v, want %v", test.role, got, test.want)
		}
	}
}

func TestValidateTypeCandidateRejectsUnknownRole(t *testing.T) {
	candidate := TypeCandidate{
		SourceID:       "source",
		Target:         ToNode{NodeKind: KindType, Name: "T"},
		Role:           "unknown",
		Evidence:       TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation},
		Classification: UnresolvedTargetClassification(),
	}
	if err := ValidateTypeCandidate(candidate); err == nil {
		t.Fatal("ValidateTypeCandidate() accepted an unknown role")
	}
}

func TestTypeCandidateSelectionPreservesResolutionAndConflicts(t *testing.T) {
	candidates := []TypeCandidate{
		{SourceID: "value", Target: ToNode{NodeKind: KindType, Name: "Inferred"}, Role: TypeCandidateValue, Evidence: TypeEvidence{Level: TypeEvidenceInferred, Source: TypeEvidenceSourceDataflow}, Classification: UnresolvedTargetClassification()},
		{SourceID: "value", Target: ToNode{NodeKind: KindType, Name: "A"}, Role: TypeCandidateValue, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}, Classification: UnresolvedTargetClassification()},
		{SourceID: "value", Target: ToNode{NodeKind: KindType, Name: "B"}, Role: TypeCandidateValue, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}, Classification: UnresolvedTargetClassification()},
	}
	selected := SelectEffectiveTypes(candidates)
	if len(selected) != 2 || selected[0].Target.Name != "A" || selected[1].Target.Name != "B" {
		t.Fatalf("SelectEffectiveTypes() = %#v", selected)
	}
	for _, candidate := range selected {
		if candidate.Classification.State != ResolutionUnresolved || candidate.Target.IsResolved {
			t.Fatalf("selection upgraded unresolved candidate: %#v", candidate)
		}
	}
}

func TestGroupReturnCandidatesByPosition(t *testing.T) {
	candidates := []TypeCandidate{
		{Role: TypeCandidateReturn, ReturnPosition: 1, Target: ToNode{NodeKind: KindType, Name: "B"}},
		{Role: TypeCandidateReturn, ReturnPosition: 0, Target: ToNode{NodeKind: KindType, Name: "A"}},
	}
	grouped := GroupReturnCandidatesByPosition(candidates)
	if len(grouped) != 2 || grouped[0][0].Target.Name != "A" || grouped[1][0].Target.Name != "B" {
		t.Fatalf("GroupReturnCandidatesByPosition() = %#v", grouped)
	}
}

func TestSelectEffectiveTypesSelectsEachReturnSlotIndependently(t *testing.T) {
	candidates := []TypeCandidate{
		{Role: TypeCandidateReturn, ReturnPosition: 0, Evidence: TypeEvidence{Level: TypeEvidenceDeclared, Source: TypeEvidenceSourceASTAnnotation}},
		{Role: TypeCandidateReturn, ReturnPosition: 1, Evidence: TypeEvidence{Level: TypeEvidenceInferred, Source: TypeEvidenceSourceDataflow}},
	}
	selected := SelectEffectiveTypes(candidates)
	if len(selected) != 2 || selected[0].ReturnPosition != 0 || selected[1].ReturnPosition != 1 {
		t.Fatalf("selected return slots = %#v", selected)
	}
}
