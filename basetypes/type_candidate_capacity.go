package basetypes

import "fmt"

// TypeCandidateCapacityFact records bounded admission for one provider and type slot.
type TypeCandidateCapacityFact struct {
	Provider       string            `json:"provider"`
	Role           TypeCandidateRole `json:"role"`
	ReturnPosition int               `json:"return_position,omitempty"`
	OriginalCount  int               `json:"original_count"`
	RetainedCount  int               `json:"retained_count"`
	Overflowed     bool              `json:"overflowed"`
}

// ValidateTypeCandidateCapacityFact checks provider, slot, and count invariants.
func ValidateTypeCandidateCapacityFact(fact TypeCandidateCapacityFact) error {
	if fact.Provider == "" {
		return fmt.Errorf("type candidate capacity requires provider")
	}
	if !IsValidTypeCandidateRole(fact.Role) {
		return fmt.Errorf("type candidate capacity role %q is not allowed", fact.Role)
	}
	if fact.Role != TypeCandidateReturn && fact.ReturnPosition != 0 {
		return fmt.Errorf("only return capacity may use a return position")
	}
	if fact.ReturnPosition < 0 || fact.OriginalCount < 0 || fact.RetainedCount < 0 {
		return fmt.Errorf("type candidate capacity counts and position cannot be negative")
	}
	if fact.RetainedCount > MaxTypeCandidatesPerProviderSlot || fact.RetainedCount > fact.OriginalCount {
		return fmt.Errorf("type candidate capacity retained count is invalid")
	}
	if fact.Overflowed != (fact.OriginalCount > fact.RetainedCount) {
		return fmt.Errorf("type candidate capacity overflow state is inconsistent")
	}
	return nil
}
