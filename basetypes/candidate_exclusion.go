package basetypes

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// EvidenceVerdict distinguishes support, explicit conflict, and missing facts.
type EvidenceVerdict uint8

const (
	EvidenceUnknown EvidenceVerdict = iota
	EvidenceMatch
	EvidenceConflict
)

// CandidateExclusion records one explicit reason why a candidate was removed.
type CandidateExclusion struct {
	CandidateID string             `json:"candidate_id"`
	Evidence    ResolutionEvidence `json:"resolution_evidence,omitempty"`
	Reason      string             `json:"reason"`
	Detail      string             `json:"detail,omitempty"`
}

// NormalizeCandidateExclusions validates, deduplicates, and sorts exclusions.
func NormalizeCandidateExclusions(values []CandidateExclusion) ([]CandidateExclusion, error) {
	byKey := make(map[string]CandidateExclusion, len(values))
	for _, value := range values {
		value.CandidateID = strings.TrimSpace(value.CandidateID)
		value.Reason = strings.TrimSpace(value.Reason)
		value.Detail = strings.TrimSpace(value.Detail)
		if value.CandidateID == "" || value.Reason == "" {
			return nil, fmt.Errorf("candidate exclusion requires candidate_id and reason")
		}
		key := value.CandidateID + "\x00" + value.Reason + "\x00" + value.Detail
		if previous, exists := byKey[key]; exists {
			value.Evidence |= previous.Evidence
		}
		byKey[key] = value
	}
	result := make([]CandidateExclusion, 0, len(byKey))
	for _, value := range byKey {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CandidateID != result[j].CandidateID {
			return result[i].CandidateID < result[j].CandidateID
		}
		if result[i].Reason != result[j].Reason {
			return result[i].Reason < result[j].Reason
		}
		return result[i].Detail < result[j].Detail
	})
	return result, nil
}

// DecodeCandidateExclusions converts JSON-shaped metadata into exclusions.
func DecodeCandidateExclusions(value any) ([]CandidateExclusion, error) {
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case *candidateExclusionSet:
		if typed == nil {
			return nil, nil
		}
		return slices.Clone(typed.items), nil
	case []CandidateExclusion:
		return NormalizeCandidateExclusions(typed)
	case []any:
		values := make([]CandidateExclusion, 0, len(typed))
		for _, raw := range typed {
			mapped, ok := raw.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("candidate exclusion has unsupported item %T", raw)
			}
			values = append(values, CandidateExclusion{
				CandidateID: candidateString(mapped["candidate_id"]),
				Evidence:    candidateEvidenceNumber(mapped["resolution_evidence"]),
				Reason:      candidateString(mapped["reason"]), Detail: candidateString(mapped["detail"]),
			})
		}
		return NormalizeCandidateExclusions(values)
	default:
		return nil, fmt.Errorf("candidate exclusions has unsupported type %T", value)
	}
}

// candidateExclusionSet holds only scalar records in private, replace-only storage.
type candidateExclusionSet struct {
	items []CandidateExclusion
}

// FreezeCandidateExclusions normalizes exclusions for graph metadata without
// retaining an alias to the caller's slice. Empty exclusions return nil.
func FreezeCandidateExclusions(values []CandidateExclusion) (any, error) {
	items, err := NormalizeCandidateExclusions(values)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &candidateExclusionSet{items: items}, nil
}

// IsFrozenCandidateExclusions reports whether snapshots may share this payload.
func IsFrozenCandidateExclusions(value any) bool {
	_, ok := value.(*candidateExclusionSet)
	return ok
}

// MarshalJSON preserves the existing ordered array representation.
func (set *candidateExclusionSet) MarshalJSON() ([]byte, error) {
	if set == nil {
		return []byte("null"), nil
	}
	return json.Marshal(set.items)
}
