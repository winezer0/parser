package basetypes

import "fmt"

// TypeSlotFact preserves a declared type slot that has no unique nominal target.
type TypeSlotFact struct {
	Role           TypeCandidateRole   `json:"role"`
	ReturnPosition int                 `json:"return_position,omitempty"`
	Raw            string              `json:"raw,omitempty"`
	Annotation     TypeAnnotationState `json:"annotation"`
	Shape          DeclaredTypeShape   `json:"shape,omitempty"`
	Evidence       TypeEvidence        `json:"evidence"`
	Reason         TypeDecisionReason  `json:"reason,omitempty"`
}

// ValidateTypeSlotFact validates a target-free declared type slot.
func ValidateTypeSlotFact(fact TypeSlotFact) error {
	if !IsValidTypeCandidateRole(fact.Role) {
		return fmt.Errorf("type slot role %q is not allowed", fact.Role)
	}
	if fact.Role != TypeCandidateReturn && fact.ReturnPosition != 0 {
		return fmt.Errorf("only return slots may use a return position")
	}
	if fact.ReturnPosition < 0 {
		return fmt.Errorf("return position cannot be negative")
	}
	if fact.Annotation == "" || fact.Evidence.Level == "" || fact.Evidence.Source == "" {
		return fmt.Errorf("type slot requires annotation and evidence")
	}
	if fact.Reason == "" || fact.Reason == TypeDecisionNone {
		return fmt.Errorf("type slot requires decision reason")
	}
	if fact.Annotation == TypeAnnotationAbsent {
		if fact.Raw != "" {
			return fmt.Errorf("absent type slot cannot carry raw declaration")
		}
		if fact.Evidence.Source != TypeEvidenceSourceFallback || fact.Evidence.Level != TypeEvidenceUnavailable {
			return fmt.Errorf("absent type slot requires fallback evidence")
		}
		if fact.Reason != TypeDecisionMissingAnnotation && fact.Reason != TypeDecisionUnboundedGeneric {
			return fmt.Errorf("absent type slot requires missing or unbounded reason")
		}
	} else if fact.Raw == "" {
		return fmt.Errorf("annotated type slot requires raw declaration")
	}
	return nil
}
