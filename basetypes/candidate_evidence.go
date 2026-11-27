package basetypes

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// CandidateEvidence describes one canonical non-authoritative resolver candidate.
type CandidateEvidence struct {
	CandidateID string             `json:"candidate_id"`
	Supports    []CandidateSupport `json:"supports"`
}

// CandidateSupport explains one normalized semantic reason for retaining a candidate.
type CandidateSupport struct {
	Origin             string             `json:"origin,omitempty"`
	MatchType          string             `json:"match_type"`
	ResolutionEvidence ResolutionEvidence `json:"resolution_evidence,omitempty"`
	Reason             string             `json:"reason"`
	ImportPath         string             `json:"import_path,omitempty"`
	ImportedName       string             `json:"imported_name,omitempty"`
}

// NormalizeCandidateEvidence validates, merges, and deterministically sorts candidate evidence.
func NormalizeCandidateEvidence(values []CandidateEvidence) ([]CandidateEvidence, error) {
	byID := make(map[string]CandidateEvidence, len(values))
	order := make([]string, 0, len(values))
	for _, value := range values {
		value.CandidateID = strings.TrimSpace(value.CandidateID)
		if value.CandidateID == "" {
			return nil, fmt.Errorf("candidate evidence requires candidate_id")
		}
		if len(value.Supports) == 0 {
			return nil, fmt.Errorf("candidate %q requires at least one support", value.CandidateID)
		}
		existing, exists := byID[value.CandidateID]
		if !exists {
			order = append(order, value.CandidateID)
		}
		existing.CandidateID = value.CandidateID
		supports, err := mergeCandidateSupports(existing.Supports, value.Supports)
		if err != nil {
			return nil, fmt.Errorf("candidate %q: %w", value.CandidateID, err)
		}
		existing.Supports = supports
		byID[value.CandidateID] = existing
	}
	result := make([]CandidateEvidence, 0, len(byID))
	for _, candidateID := range order {
		result = append(result, byID[candidateID])
	}
	return result, nil
}

// DecodeCandidateEvidence converts JSON-shaped metadata into the canonical candidate contract.
func DecodeCandidateEvidence(value any) ([]CandidateEvidence, error) {
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case []CandidateEvidence:
		return NormalizeCandidateEvidence(typed)
	case []any:
		values := make([]CandidateEvidence, 0, len(typed))
		for _, raw := range typed {
			item, err := decodeCandidateEvidenceItem(raw)
			if err != nil {
				return nil, err
			}
			values = append(values, item)
		}
		return NormalizeCandidateEvidence(values)
	case []map[string]any:
		values := make([]CandidateEvidence, 0, len(typed))
		for _, raw := range typed {
			item, err := decodeCandidateEvidenceItem(raw)
			if err != nil {
				return nil, err
			}
			values = append(values, item)
		}
		return NormalizeCandidateEvidence(values)
	default:
		return nil, fmt.Errorf("candidate evidence has unsupported type %T", value)
	}
}

// HasCandidateEvidence reports whether an edge retains at least one concrete candidate.
func HasCandidateEvidence(edge *Edge) bool {
	if edge == nil || edge.Meta == nil {
		return false
	}
	if values, err := DecodeCandidateEvidence(edge.Meta[MetaCandidateEvidence]); err == nil && len(values) > 0 {
		return true
	}
	switch value := edge.Meta[MetaCandidateCount].(type) {
	case int:
		return value > 0
	case int64:
		return value > 0
	case float64:
		return value > 0
	default:
		return false
	}
}

// HasTargetSelectionCandidateEvidence reports whether retained candidates can
// still affect the primary target. Dynamic-dispatch alternatives are audit
// branches and therefore do not make a concrete primary target provisional.
func HasTargetSelectionCandidateEvidence(edge *Edge) bool {
	if edge == nil || edge.Meta == nil {
		return false
	}
	if candidateEvidenceIsIncomplete(edge) {
		return true
	}
	rawEvidence, hasStructuredEvidence := edge.Meta[MetaCandidateEvidence]
	values, err := DecodeCandidateEvidence(rawEvidence)
	if err != nil {
		if hasStructuredEvidence && rawEvidence != nil {
			return true
		}
		return HasCandidateEvidence(edge)
	}
	if len(values) == 0 {
		return HasCandidateEvidence(edge)
	}
	for _, candidate := range values {
		for _, support := range candidate.Supports {
			if support.MatchType != CandidateMatchDynamicDispatch {
				return true
			}
		}
	}
	return false
}

func candidateEvidenceIsIncomplete(edge *Edge) bool {
	if edge == nil || edge.Meta == nil {
		return false
	}
	value, exists := edge.Meta[MetaCandidateTruncated]
	if !exists || value == nil {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case int:
		return typed != 0
	case int64:
		return typed != 0
	case float64:
		return typed != 0
	default:
		// An invalid truncation flag is incomplete evidence and must not be
		// treated as proof that all retained candidates are audit-only.
		return true
	}
}

// HasAuditCandidateEvidence reports whether every retained candidate is a
// query-only dynamic-dispatch alternative.
func HasAuditCandidateEvidence(edge *Edge) bool {
	return HasCandidateEvidence(edge) && !HasTargetSelectionCandidateEvidence(edge)
}

// ClearCandidateEvidence removes provisional alternatives after a target is confirmed.
func ClearCandidateEvidence(edge *Edge) {
	if edge == nil || edge.Meta == nil {
		return
	}
	delete(edge.Meta, MetaCandidateCount)
	delete(edge.Meta, MetaCandidateSource)
	delete(edge.Meta, MetaCandidateEvidence)
	delete(edge.Meta, MetaCandidateStatus)
	delete(edge.Meta, MetaCandidateTotal)
	delete(edge.Meta, MetaCandidateLimit)
	delete(edge.Meta, MetaCandidateTruncated)
}

// NormalizeResolutionSupports validates and merges evidence for one confirmed target.
func NormalizeResolutionSupports(values []CandidateSupport) ([]CandidateSupport, error) {
	return mergeCandidateSupports(nil, values)
}

// DecodeResolutionSupports converts JSON-shaped confirmed-target metadata.
func DecodeResolutionSupports(value any) ([]CandidateSupport, error) {
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case []CandidateSupport:
		return NormalizeResolutionSupports(typed)
	case []any:
		item, err := decodeCandidateEvidenceItem(map[string]any{"candidate_id": "confirmed", "supports": typed})
		if err != nil {
			return nil, err
		}
		return NormalizeResolutionSupports(item.Supports)
	default:
		return nil, fmt.Errorf("resolution supports has unsupported type %T", value)
	}
}

func mergeCandidateSupports(existing, incoming []CandidateSupport) ([]CandidateSupport, error) {
	byKey := make(map[string]CandidateSupport, len(existing)+len(incoming))
	for _, support := range append(append([]CandidateSupport(nil), existing...), incoming...) {
		support.ImportPath = normalizeCandidateImportPath(support.ImportPath)
		if err := ValidateCandidateSupport(support); err != nil {
			return nil, err
		}
		key := candidateSupportKey(support)
		if previous, ok := byKey[key]; ok {
			support.ResolutionEvidence |= previous.ResolutionEvidence
		}
		byKey[key] = support
	}
	result := make([]CandidateSupport, 0, len(byKey))
	for _, support := range byKey {
		result = append(result, support)
	}
	sort.Slice(result, func(i, j int) bool { return candidateSupportKey(result[i]) < candidateSupportKey(result[j]) })
	return result, nil
}

// ValidateCandidateSupport rejects unsupported or internally inconsistent candidate evidence.
func ValidateCandidateSupport(support CandidateSupport) error {
	if support.MatchType == "" || support.Reason == "" {
		return fmt.Errorf("candidate support requires match_type and reason")
	}
	if support.MatchType == CandidateMatchFinalGuard {
		return fmt.Errorf("candidate support cannot persist final_guard")
	}
	if support.Origin != "" && !IsKnownOrigin(support.Origin) {
		return fmt.Errorf("candidate support has unknown origin %q", support.Origin)
	}
	switch support.MatchType {
	case CandidateMatchImportPath:
		if support.ImportPath == "" || support.ResolutionEvidence&(EvidenceExplicitImport|EvidenceModuleBinding) == 0 {
			return fmt.Errorf("import_path support requires path and import evidence")
		}
	case CandidateMatchReceiverType:
		if support.ResolutionEvidence&EvidenceReceiverType == 0 {
			return fmt.Errorf("receiver_type support requires receiver evidence")
		}
	case CandidateMatchDynamicDispatch:
		if support.ResolutionEvidence&(EvidenceHeuristic|EvidenceRuntimeEnvironment) == 0 {
			return fmt.Errorf("dynamic_dispatch support requires heuristic or runtime evidence")
		}
	}
	return nil
}

func decodeCandidateEvidenceItem(value any) (CandidateEvidence, error) {
	item, ok := value.(map[string]any)
	if !ok {
		return CandidateEvidence{}, fmt.Errorf("candidate evidence item has unsupported type %T", value)
	}
	result := CandidateEvidence{CandidateID: candidateString(item[MetaCandidateID])}
	rawSupports, ok := item["supports"]
	if !ok {
		return CandidateEvidence{}, fmt.Errorf("candidate %q is missing supports", result.CandidateID)
	}
	values, ok := rawSupports.([]any)
	if !ok {
		return CandidateEvidence{}, fmt.Errorf("candidate %q supports has unsupported type %T", result.CandidateID, rawSupports)
	}
	for _, raw := range values {
		mapped, ok := raw.(map[string]any)
		if !ok {
			return CandidateEvidence{}, fmt.Errorf("candidate %q support has unsupported type %T", result.CandidateID, raw)
		}
		result.Supports = append(result.Supports, CandidateSupport{
			Origin: candidateString(mapped["origin"]), MatchType: candidateString(mapped["match_type"]),
			ResolutionEvidence: candidateEvidenceNumber(mapped["resolution_evidence"]), Reason: candidateString(mapped["reason"]),
			ImportPath: candidateString(mapped["import_path"]), ImportedName: candidateString(mapped["imported_name"]),
		})
	}
	return result, nil
}

func candidateSupportKey(support CandidateSupport) string {
	return support.MatchType + "\x00" + support.Origin + "\x00" + support.Reason + "\x00" + support.ImportPath + "\x00" + support.ImportedName
}

func normalizeCandidateImportPath(value string) string {
	return strings.Trim(strings.ReplaceAll(strings.TrimSpace(value), "\\", "/"), "/")
}

func candidateString(value any) string {
	text, _ := value.(string)
	return text
}

// candidateEvidenceNumber preserves exact JSON bitmasks within their uint32 range.
func candidateEvidenceNumber(value any) ResolutionEvidence {
	switch typed := value.(type) {
	case json.Number:
		parsed, err := strconv.ParseUint(typed.String(), 10, 32)
		if err != nil {
			return EvidenceNone
		}
		return ResolutionEvidence(parsed)
	case float64:
		return ResolutionEvidence(typed)
	case int:
		return ResolutionEvidence(typed)
	case uint32:
		return ResolutionEvidence(typed)
	case ResolutionEvidence:
		return typed
	default:
		return EvidenceNone
	}
}
