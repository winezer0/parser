package basetypes

import (
	"encoding/json"
	"fmt"
)

// NormalizeEdge ?????????????
// ?? edge ????????? import ? Source???? Tier?
func NormalizeEdge(edge *Edge) {
	if edge == nil {
		return
	}
	if edge.Kind == EdgeImports {
		edge.Source = NormalizeImportSource(edge.Source)
		if edge.Meta != nil {
			edge.Meta = ApplyImportSourceMeta(edge.Meta, edge.Source)
		}
	}
	if edge.Origin == "" {
		edge.Origin = OriginTierByEdge(edge.Kind, edge.Confidence, "")
	}
	if edge.Tier == "" {
		edge.Tier = OriginToTier(edge.Origin)
	}
}

// NormalizeEdges ?????????????????
// ?? result ???????????????
func (r *ExtractionResult) NormalizeEdges() {
	if r == nil {
		return
	}
	for _, edge := range r.Edges {
		NormalizeEdge(edge)
	}
}

// DeduplicateEdges ????????????????
// ?? result ????????????????????????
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

// StableEdgeSignature ??????????????????????
// ?? edge ?????????? Origin/Tier?????????????????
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
		existing.Tier = OriginToTier(incoming.Origin)
	}
	if incoming.Confidence > existing.Confidence {
		existing.Confidence = incoming.Confidence
		existing.ConfidenceLabel = incoming.ConfidenceLabel
	}
}
