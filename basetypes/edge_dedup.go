package basetypes

import (
	"encoding/json"
	"fmt"
)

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
// Origin is intentionally excluded so the same logical edge can be merged across parse sources.
func StableEdgeSignature(edge *Edge) string {
	if edge == nil {
		return "<nil>"
	}
	argCount := ""
	if edge.ArgCount != nil {
		argCount = fmt.Sprintf("%d", *edge.ArgCount)
	}
	meta, _ := json.Marshal(edge.Meta)
	return fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d\x00%s\x00%s\x00%s",
		edge.From, edge.To, edge.Kind, edge.SourceFile, edge.Line,
		edge.Source, edge.Alias, argCount+string(meta))
}

func mergeDuplicateEdge(existing, incoming *Edge) {
	if existing == nil || incoming == nil {
		return
	}
	if OriginRank(incoming.Origin) > OriginRank(existing.Origin) {
		existing.Origin = incoming.Origin
	}
	if incoming.Confidence > existing.Confidence {
		existing.Confidence = incoming.Confidence
		existing.ConfidenceLabel = incoming.ConfidenceLabel
	}
}
