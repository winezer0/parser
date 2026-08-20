package basetypes

import (
	"encoding/json"
	"fmt"
)

var nonIdentityEdgeMetaKeys = map[string]struct{}{
	MetaSemanticSource: {},
	MetaRefContext:     {},
	MetaReturnUsage:    {},
	MetaConfidence:     {},
	MetaOrigin:         {},
}

// NormalizeEdge normalizes the edge before indexing or deduplication.
// It fixes import-source fields and fills the derived origin value.
func (e *Edge) NormalizeEdge() {
	if e == nil {
		return
	}
	if e.Kind == EdgeImports {
		e.Source = NormalizeImportSource(e.Source)
		ClearImportEdgeSourceMeta(e)
	}
	if e.Origin == "" {
		semanticSource, _ := e.Meta[MetaSemanticSource].(string)
		e.Origin = OriginTierByEdge(e.Kind, e.Confidence, semanticSource)
	}
}

// MergeEdgeVia applies the deterministic Via conflict policy to two logical edges.
// Non-empty values outrank empty values; conflicts use lexical order as a
// stable tie-breaker because Via only represents a generation mechanism.
func MergeEdgeVia(existing, incoming *Edge) {
	if existing == nil || incoming == nil {
		return
	}
	if existing.Vias == incoming.Vias {
		return
	}
	chosen := PreferredEdgeVia(existing.Vias, incoming.Vias)
	existing.Vias = chosen
	incoming.Vias = chosen
}

// PreferredEdgeVia selects the stable representative for two generation mechanisms.
func PreferredEdgeVia(left, right string) string {
	if left == "" {
		return right
	}
	if right == "" {
		return left
	}
	if left < right {
		return left
	}
	return right
}

// ClearImportEdgeSourceMeta removes mirrored source metadata from import edges.
// Exported so the tsemitter.NodeEmitter helper can call it without duplicating logic.
func ClearImportEdgeSourceMeta(edge *Edge) {
	if edge == nil || edge.Kind != EdgeImports || edge.Meta == nil {
		return
	}
	delete(edge.Meta, MetaSource)
}

// PromoteImportNodeSource promotes temporary import metadata into Node.Source.
// Exported so the tsemitter.NodeEmitter helper can call it without duplicating logic.
func PromoteImportNodeSource(node *Node) {
	if node == nil || node.Kind != KindImport || node.Meta == nil {
		return
	}
	if source, ok := node.Meta[MetaSource].(string); ok {
		node.Source = NormalizeImportSource(source)
	}
	delete(node.Meta, MetaSource)
}

// NormalizeEdges normalizes all edges in the extraction result.
// It updates edges in place before downstream processing.
func (r *ExtractionResult) NormalizeEdges() {
	if r == nil {
		return
	}
	for _, edge := range r.Edges {
		edge.NormalizeEdge()
	}
}

// DeduplicateEdges merges duplicate edges in the extraction result.
// Duplicate detection ignores origin so better parse results can upgrade existing edges.
func (r *ExtractionResult) DeduplicateEdges() {
	if r == nil || len(r.Edges) < 2 {
		return
	}
	r.NormalizeEdges()
	index := make(map[string]int, len(r.Edges))
	out := r.Edges[:0]
	for _, edge := range r.Edges {
		if edge == nil {
			continue
		}
		key := StableEdgeSignature(edge)
		if pos, ok := index[key]; ok {
			mergeDuplicateEdge(out[pos], edge)
			continue
		}
		index[key] = len(out)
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
	return fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d\x00%s\x00%s\x00%s",
		edge.From, edge.To, edge.Kind, edge.SourceFile, edge.Line,
		edge.Source, edge.Alias, argCount+string(meta))
}

func mergeDuplicateEdge(existing, incoming *Edge) {
	if existing == nil || incoming == nil {
		return
	}
	MergeEdgeVia(existing, incoming)
	mergeDerivedEdgeMeta(existing, incoming)
	if OriginRank(incoming.Origin) > OriginRank(existing.Origin) {
		existing.Origin = incoming.Origin
	}
	if incoming.Confidence > existing.Confidence {
		existing.Confidence = incoming.Confidence
		existing.ConfidenceLabel = incoming.ConfidenceLabel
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
