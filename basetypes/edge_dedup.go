package basetypes

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

var nonIdentityEdgeMetaKeys = map[string]struct{}{
	MetaSemanticSource:                     {},
	MetaSemanticSources:                    {},
	MetaRefContext:                         {},
	MetaReturnUsage:                        {},
	MetaOrigin:                             {},
	MetaDynamicMechanism:                   {},
	MetaDynamicExpression:                  {},
	MetaDynamicKeyKind:                     {},
	MetaDynShape:                           {},
	MetaDynKey:                             {},
	MetaDynReceiver:                        {},
	MetaCandidateCount:                     {},
	MetaCandidateSource:                    {},
	MetaCandidateEvidence:                  {},
	MetaCandidateStatus:                    {},
	MetaCandidateTotal:                     {},
	MetaCandidateLimit:                     {},
	MetaCandidateTruncated:                 {},
	MetaCallablePolicyRejectedReasons:      {},
	MetaCallablePolicyIndeterminateReasons: {},
	MetaCallablePolicyRejectedCount:        {},
	MetaCallablePolicyIndeterminateCount:   {},
	MetaResolverReason:                     {},
	MetaCallContentMode:                    {},
	MetaSynthetic:                          {},
	MetaProvenance:                         {},
	MetaSynthesizedBy:                      {},
}

// NormalizeEdge normalizes the edge before indexing or deduplication.
// It canonicalizes structured resolution fields and fills the derived origin value.
func (e *Edge) NormalizeEdge() {
	if e == nil {
		return
	}
	if source := e.UnresolvedSource; source != nil && source.ID != e.From {
		e.UnresolvedSource = nil
	}
	target := normalizeEdgeTarget(e)
	e.Vias = NormalizeVias(e.Vias)
	if e.Meta != nil && len(e.Meta) == 0 {
		e.Meta = nil
	}
	if e.Origin == "" {
		e.Origin = OriginForEdgeEvidence(e.Kind, 0)
	}
	if e.Origin == OriginASTInferredFallback && target.ID != "" && target.IsResolved {
		e.Origin = OriginASTInferred
	}
	if e.Origin == OriginASTInferredFallback || e.Origin == OriginSpeculative {
		if e.Meta == nil {
			e.Meta = make(map[string]any)
		}
		if _, exists := e.Meta[MetaResolverReason]; !exists {
			if e.Origin == OriginSpeculative {
				e.Meta[MetaResolverReason] = ResolverReasonCrossFileOrDynamic
			} else {
				e.Meta[MetaResolverReason] = ResolverReasonUnresolvedTarget
			}
		}
	}
}

// normalizeEdgeTarget reads available identity facts without adding them during a graph copy.
func normalizeEdgeTarget(e *Edge) ToNode {
	if target := e.UnresolvedTarget; target != nil && target.ID == e.To {
		return *target
	}
	e.UnresolvedTarget = nil
	return e.TargetIdentity()
}

// StableEdgeSignature returns a stable signature for deduplicating logical edges.
// Origin and derived/provenance metadata are intentionally excluded so the same
// logical edge can be merged across parse sources and query projections.
func StableEdgeSignature(edge *Edge) string {
	if edge == nil {
		return "<nil>"
	}
	argCount := ""
	if edge.ArgCount != nil {
		argCount = edge.ArgCount.String()
	}
	meta, _ := json.Marshal(nonIdentityEdgeMeta(edge.Meta))
	return fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d\x00%d\x00%d\x00%d\x00%d\x00%d\x00%d\x00%s\x00%s",
		edge.From, edge.To, edge.Kind, edge.SourceFile, edge.Line, edge.SourceCol,
		edge.TargetModuleClass, edge.ResolutionState, edge.TargetRelation, edge.ResolutionEvidence, edge.CallBoundaryKind,
		CanonicalEdgeAlias(edge), argCount+string(meta))
}

// MergeDuplicateEdge merges an incoming logical duplicate into an indexed edge.
func MergeDuplicateEdge(existing, incoming *Edge) {
	if existing == nil || incoming == nil {
		return
	}
	existing.Vias = MergeVias(existing.Vias, incoming.Vias)
	if existing.UnresolvedSource == nil && incoming.UnresolvedSource != nil && incoming.UnresolvedSource.ID == existing.From {
		existing.UnresolvedSource = incoming.UnresolvedSource.Clone()
	}
	if existing.SyntheticTarget == nil && incoming.SyntheticTarget != nil && incoming.SyntheticTarget.ID == existing.To {
		existing.SyntheticTarget = incoming.SyntheticTarget.Clone()
	}
	mergeEdgeResolution(existing, incoming)
	mergeDerivedEdgeMeta(existing, incoming)
	if OriginScore(incoming.Origin) > OriginScore(existing.Origin) {
		existing.Origin = incoming.Origin
	}
	if OriginScore(existing.Origin) <= OriginScore(OriginTextMatched) {
		mergeLowConfidenceEdgeMeta(existing, incoming)
	}
}

// CloneEdgeWithMeta returns an edge copy enriched with derived metadata.
func CloneEdgeWithMeta(edge *Edge, additions map[string]any) *Edge {
	if edge == nil {
		return nil
	}
	clone := *edge
	clone.UnresolvedSource = edge.UnresolvedSource.Clone()
	clone.UnresolvedTarget = edge.UnresolvedTarget.Clone()
	clone.SyntheticTarget = edge.SyntheticTarget.Clone()
	clone.Vias = append([]string(nil), edge.Vias...)
	if len(edge.Meta)+len(additions) > 0 {
		clone.Meta = make(map[string]any, len(edge.Meta)+len(additions))
		for key, value := range edge.Meta {
			clone.Meta[key] = value
		}
		for key, value := range additions {
			clone.Meta[key] = value
		}
	}
	return &clone
}

func mergeEdgeResolution(existing, incoming *Edge) {
	if existing.TargetModuleClass == ModuleUnknown {
		existing.TargetModuleClass = incoming.TargetModuleClass
	}
	if existing.ResolutionState == ResolutionUnspecified {
		existing.ResolutionState = incoming.ResolutionState
	}
	if existing.TargetRelation == RelationUnknown {
		existing.TargetRelation = incoming.TargetRelation
	}
	existing.ResolutionEvidence |= incoming.ResolutionEvidence
	if existing.CallBoundaryKind == CallBoundaryCode {
		existing.CallBoundaryKind = incoming.CallBoundaryKind
	}
}

func mergeLowConfidenceEdgeMeta(existing, incoming *Edge) {
	if existing == nil || incoming == nil || len(incoming.Meta) == 0 {
		return
	}
	if existing.Meta == nil {
		existing.Meta = make(map[string]any)
	}
	for _, key := range []string{MetaSynthetic, MetaResolverReason} {
		if _, exists := existing.Meta[key]; exists {
			continue
		}
		if value, ok := incoming.Meta[key]; ok {
			existing.Meta[key] = value
		}
	}
}

func mergeDerivedEdgeMeta(existing, incoming *Edge) {
	if existing == nil || incoming == nil || len(incoming.Meta) == 0 {
		return
	}
	if existing.Meta == nil {
		existing.Meta = make(map[string]any)
	}
	if binding, ok := FrameworkBindingFromMeta(incoming.Meta); ok && binding.Valid() {
		existing.Meta = ApplyFrameworkBinding(existing.Meta, binding)
	}
	for _, key := range []string{MetaRefContext, MetaReturnUsage} {
		incomingValue, incomingOK := incoming.Meta[key].(string)
		if !incomingOK || incomingValue == "" {
			continue
		}
		existingValue, existingOK := existing.Meta[key].(string)
		if !existingOK || existingValue == "" || incomingValue < existingValue {
			existing.Meta[key] = incomingValue
		}
	}
	mergeCallContentMode(existing, incoming)
}

func mergeCallContentMode(existing, incoming *Edge) {
	incomingMode, ok := incoming.Meta[MetaCallContentMode].(string)
	if !ok || incomingMode == "" {
		return
	}
	existingMode, exists := existing.Meta[MetaCallContentMode].(string)
	if !exists || existingMode == "" {
		existing.Meta[MetaCallContentMode] = incomingMode
		return
	}
	if existingMode != incomingMode {
		existing.Meta[MetaCallContentMode] = CallContentModeUnknown
	}
}

func nonIdentityEdgeMeta(meta map[string]any) map[string]any {
	if len(meta) == 0 {
		return nil
	}
	filtered := make(map[string]any, len(meta))
	for key, value := range meta {
		if _, excluded := nonIdentityEdgeMetaKeys[key]; !excluded {
			filtered[key] = value
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	return filtered
}

// NormalizeVias returns a sorted, deduplicated copy of generation mechanisms.
// Empty and whitespace-only values are discarded, and an empty result is nil.
func NormalizeVias(vias []string) []string {
	if len(vias) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(vias))
	result := make([]string, 0, len(vias))
	for _, value := range vias {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	if len(result) == 0 {
		return nil
	}
	sort.Strings(result)
	return result
}

// MergeVias returns the normalized union of two generation-mechanism sets.
// Neither input slice is modified or shared by the returned slice.
func MergeVias(left, right []string) []string {
	if len(left) == 0 && len(right) == 0 {
		return nil
	}
	merged := make([]string, 0, len(left)+len(right))
	merged = append(merged, left...)
	merged = append(merged, right...)
	return NormalizeVias(merged)
}
