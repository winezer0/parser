package basetypes

import (
	"fmt"
	"sort"
)

// MaxTypeCandidatesPerProviderSlot bounds persisted semantic evidence per provider and slot.
const MaxTypeCandidatesPerProviderSlot = 8

// TypeCandidateRole identifies how a candidate is consumed.
type TypeCandidateRole string

const (
	TypeCandidateValue     TypeCandidateRole = "value"
	TypeCandidateReturn    TypeCandidateRole = "return"
	TypeCandidateReceiver  TypeCandidateRole = "receiver"
	TypeCandidateParameter TypeCandidateRole = "parameter"
)

// IsValidTypeCandidateRole reports whether role is part of the shared type-evidence contract.
func IsValidTypeCandidateRole(role TypeCandidateRole) bool {
	switch role {
	case TypeCandidateValue, TypeCandidateReturn, TypeCandidateReceiver, TypeCandidateParameter:
		return true
	default:
		return false
	}
}

// TypeCandidate is the storage-neutral representation of one possible type.
type TypeCandidate struct {
	SourceID       string
	Target         ToNode
	Role           TypeCandidateRole
	ReturnPosition int
	Raw            string
	Annotation     TypeAnnotationState
	Evidence       TypeEvidence
	Classification TargetClassification
	Reason         TypeDecisionReason
}

// TargetID returns the persisted target identity without re-encoding adapters.
func (candidate TypeCandidate) TargetID() string {
	if candidate.Target.ID != "" {
		return candidate.Target.ID
	}
	return candidate.Target.ToNodeID()
}

// ValidateTypeCandidate checks candidate identity, evidence, and slot invariants.
func ValidateTypeCandidate(candidate TypeCandidate) error {
	if candidate.SourceID == "" {
		return fmt.Errorf("type candidate requires source identity")
	}
	if candidate.Target.ID == "" && candidate.Target.SymbolName() == "" && candidate.Target.QualName == "" {
		return fmt.Errorf("type candidate requires target identity")
	}
	if !isDeclaredTypeTargetKind(candidate.Target.NodeKind) {
		return fmt.Errorf("type candidate target kind %q is not allowed", candidate.Target.NodeKind)
	}
	if !IsValidTypeCandidateRole(candidate.Role) {
		return fmt.Errorf("type candidate role %q is not allowed", candidate.Role)
	}
	if candidate.Evidence.Level == "" || candidate.Evidence.Source == "" {
		return fmt.Errorf("type candidate requires evidence level and source")
	}
	if candidate.Role != TypeCandidateReturn && candidate.ReturnPosition != 0 {
		return fmt.Errorf("only return candidates may use a return position")
	}
	if candidate.ReturnPosition < 0 {
		return fmt.Errorf("return position cannot be negative")
	}
	if candidate.Classification.State == ResolutionResolved && !candidate.Target.IsResolved {
		return fmt.Errorf("resolved candidate requires resolved target")
	}
	if candidate.Evidence.Source == TypeEvidenceSourceFallback {
		if candidate.Evidence.Level != TypeEvidenceUnavailable || candidate.Annotation != TypeAnnotationAbsent {
			return fmt.Errorf("fallback candidate requires unavailable evidence and absent annotation")
		}
		if candidate.Reason != TypeDecisionMissingAnnotation && candidate.Reason != TypeDecisionUnboundedGeneric {
			return fmt.Errorf("fallback candidate requires a fallback decision reason")
		}
		if candidate.Classification.State == ResolutionResolved || candidate.Target.IsResolved {
			return fmt.Errorf("fallback candidate cannot be resolved")
		}
	}
	return nil
}

// TypeCandidatePriority returns the canonical evidence ordering without changing resolution state.
func TypeCandidatePriority(candidate TypeCandidate) int {
	switch candidate.Evidence.Source {
	case TypeEvidenceSourceASTAnnotation:
		return 6
	case TypeEvidenceSourceDocAnnotation:
		return 5
	case TypeEvidenceSourceLSP, TypeEvidenceSourceSCIP, TypeEvidenceSourceGoTypes:
		return 4
	case TypeEvidenceSourceConstructorDataflow, TypeEvidenceSourceDataflow:
		return 3
	case TypeEvidenceSourceTextual:
		return 2
	case TypeEvidenceSourceFallback:
		return 1
	}
	switch candidate.Evidence.Level {
	case TypeEvidenceDeclared:
		return 6
	case TypeEvidenceAnnotated:
		return 5
	case TypeEvidenceSemantic:
		return 4
	case TypeEvidenceInferred:
		return 3
	case TypeEvidenceTextual:
		return 2
	default:
		return 1
	}
}

// SortTypeCandidates returns a stable copy ordered by slot and evidence priority.
func SortTypeCandidates(candidates []TypeCandidate) []TypeCandidate {
	result := append([]TypeCandidate(nil), candidates...)
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].ReturnPosition != result[j].ReturnPosition {
			return result[i].ReturnPosition < result[j].ReturnPosition
		}
		return TypeCandidatePriority(result[i]) > TypeCandidatePriority(result[j])
	})
	return result
}

// SelectEffectiveTypes keeps all candidates tied at the strongest evidence level per slot.
func SelectEffectiveTypes(candidates []TypeCandidate) []TypeCandidate {
	if len(candidates) == 0 {
		return nil
	}
	type slot struct {
		role     TypeCandidateRole
		position int
	}
	best := make(map[slot]int)
	for _, candidate := range candidates {
		key := slot{role: candidate.Role}
		if candidate.Role == TypeCandidateReturn {
			key.position = candidate.ReturnPosition
		}
		priority := TypeCandidatePriority(candidate)
		if current, ok := best[key]; !ok || priority > current {
			best[key] = priority
		}
	}
	selected := make([]TypeCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		key := slot{role: candidate.Role}
		if candidate.Role == TypeCandidateReturn {
			key.position = candidate.ReturnPosition
		}
		if TypeCandidatePriority(candidate) == best[key] {
			selected = append(selected, candidate)
		}
	}
	return SortTypeCandidates(selected)
}

// GroupReturnCandidatesByPosition groups return candidates without selecting between slots.
func GroupReturnCandidatesByPosition(candidates []TypeCandidate) map[int][]TypeCandidate {
	grouped := make(map[int][]TypeCandidate)
	for _, candidate := range candidates {
		if candidate.Role != TypeCandidateReturn {
			continue
		}
		grouped[candidate.ReturnPosition] = append(grouped[candidate.ReturnPosition], candidate)
	}
	for position, values := range grouped {
		grouped[position] = SortTypeCandidates(values)
	}
	return grouped
}
