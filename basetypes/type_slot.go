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
	if fact.Role == "" {
		return fmt.Errorf("type slot requires role")
	}
	if fact.Role != TypeCandidateReturn && fact.ReturnPosition != 0 {
		return fmt.Errorf("only return slots may use a return position")
	}
	if fact.ReturnPosition < 0 {
		return fmt.Errorf("return position cannot be negative")
	}
	if fact.Annotation == "" || fact.Evidence.Level == "" {
		return fmt.Errorf("type slot requires annotation and evidence")
	}
	return nil
}
