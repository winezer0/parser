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
	MetaCandidateIDs:                       {},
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
	if target := ToNodeFromID(e.To); target.NodeKind != "" {
		// Re-encode through ToNode so legacy callers cannot alter the canonical
		// endpoint representation by assigning a raw ID directly.
		e.To = target.ToNodeID()
	}
	e.Vias = NormalizeVias(e.Vias)
	e.Alias = CanonicalEdgeAlias(e)
	if e.Meta != nil && len(e.Meta) == 0 {
		e.Meta = nil
	}
	if e.Kind == EdgeImports {
		e.ResolutionEvidence |= EvidenceExplicitImport
		if e.ResolutionState == ResolutionUnspecified {
			e.ResolutionState = ResolutionUnresolved
		}
	}
	if e.Origin == "" {
		e.Origin = OriginForEdgeEvidence(e.Kind, 0)
	}
	if e.Origin == OriginASTInferredFallback && IsResolvedTarget(e.To) {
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

const metaImportModuleClass = "_import_module_class"

// ClearImportClassificationMeta removes parser-only import classification metadata.
func ClearImportClassificationMeta(edge *Edge) {
	if edge == nil || edge.Kind != EdgeImports || edge.Meta == nil {
		return
	}
	delete(edge.Meta, metaImportModuleClass)
}

// PromoteImportNodeClassification promotes parser-only import metadata into typed fields.
func PromoteImportNodeClassification(node *Node) {
	if node == nil || node.Kind != KindImport || node.Meta == nil {
		return
	}
	if class, ok := node.Meta[metaImportModuleClass].(ModuleClass); ok {
		node.ModuleClass = class
		if IsExternalModuleClass(class) {
			node.ResolutionState = ResolutionExternal
		} else {
			node.ResolutionState = ResolutionUnresolved
		}
	}
	delete(node.Meta, metaImportModuleClass)
}

// ApplyImportClassificationMeta carries typed import classification through node construction.
func ApplyImportClassificationMeta(meta map[string]any, class ModuleClass) map[string]any {
	if meta == nil {
		meta = map[string]any{}
	}
	meta[metaImportModuleClass] = class
	return meta
}

// NormalizeEdges normalizes all edges in the extraction result.
// It updates edges in place before downstream processing.
func (r *ExtractionResult) NormalizeEdges() {
	if r == nil {
		return
	}
	r.edgeIndex = nil
	out := r.Edges[:0]
	for _, edge := range r.Edges {
		if edge == nil {
			continue
		}
		edge.NormalizeEdge()
		out = append(out, edge)
	}
	r.Edges = out
}

// DetachPendingDataflowFacts removes only dataflow edges whose source is still
// unresolved and stores their compact facts for resolver-time source binding.
// Ordinary parser consumers continue to observe the complete extraction edge
// set until the indexer explicitly crosses the persistence boundary.
func (r *ExtractionResult) DetachPendingDataflowFacts() {
	if r == nil {
		return
	}
	out := r.Edges[:0]
	for _, edge := range r.Edges {
		if edge != nil && isPendingDataflowEdge(edge) {
			r.AddPendingDataflowFact(edge)
			continue
		}
		out = append(out, edge)
	}
	r.Edges = out
	r.edgeIndex = nil
}

func isPendingDataflowEdge(edge *Edge) bool {
	if edge == nil || !IsCanonicalUnresolvedTarget(edge.From) {
		return false
	}
	switch edge.Kind {
	case EdgeArgOf, EdgeReturnsTo, EdgeValueFlow:
		return true
	default:
		return false
	}
}

// DeduplicateEdges merges duplicate edges in the extraction result.
// Duplicate detection ignores origin so better parse results can upgrade existing edges.
func (r *ExtractionResult) DeduplicateEdges() {
	if r == nil {
		return
	}
	r.NormalizeEdges()
	r.edgeIndex = make(map[string]*Edge, len(r.Edges))
	out := r.Edges[:0]
	for _, edge := range r.Edges {
		if edge == nil {
			continue
		}
		key := StableEdgeSignature(edge)
		if existing := r.edgeIndex[key]; existing != nil {
			mergeDuplicateEdge(existing, edge)
			continue
		}
		r.edgeIndex[key] = edge
		out = append(out, edge)
	}
	r.Edges = out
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
		edge.TargetModuleClass, edge.ResolutionState, edge.TargetRelation, edge.ResolutionEvidence, edge.BoundaryKind,
		CanonicalEdgeAlias(edge), argCount+string(meta))
}

func mergeDuplicateEdge(existing, incoming *Edge) {
	if existing == nil || incoming == nil {
		return
	}
	existing.Vias = MergeVias(existing.Vias, incoming.Vias)
	mergeEdgeResolution(existing, incoming)
	mergeDerivedEdgeMeta(existing, incoming)
	if OriginScore(incoming.Origin) > OriginScore(existing.Origin) {
		existing.Origin = incoming.Origin
	}
	if OriginScore(existing.Origin) <= OriginScore(OriginTextMatched) {
		mergeLowConfidenceEdgeMeta(existing, incoming)
	}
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
	if existing.BoundaryKind == BoundaryCode {
		existing.BoundaryKind = incoming.BoundaryKind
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

func mergeDerivedEdgeMeta(existing, incoming *Edge) {
	if existing == nil || incoming == nil || len(incoming.Meta) == 0 {
		return
	}
	if existing.Meta == nil {
		existing.Meta = make(map[string]any)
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
