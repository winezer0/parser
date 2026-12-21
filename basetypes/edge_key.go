package basetypes

import (
	"encoding/json"
	"fmt"
	"strings"
)

// EdgeKey is the logical unique key for a relation edge, used for adjacency
// deduplication. Multiple edges with exactly the same key are merged into a
// single record.
// The line number is part of the key so repeated calls to the same target
// inside one function, such as `foo(); foo();`, remain distinct relations.
// Both endpoints are included in the key; indexing by only one endpoint would
// lose the full topology across multiple callers and call sites.
type EdgeKey struct {
	From             string   // Source node ID of the relation edge
	To               string   // Destination node ID of the relation edge
	Kind             EdgeKind // Relation edge type
	FilePath         string   // File path where the relation appears
	Line             int      // Source code line number of the relation
	SourceCol        int      // One-based UTF-8 byte column of the relation; zero is unknown.
	ArgCount         string   // Canonical accepted argument range; empty means unknown
	Alias            string   // Reserved canonical alias; currently empty for persisted edges
	RelationIdentity string   // Canonical identity for structured relation slots.
}

// EdgeKeyOf extracts the logical unique edge key from an edge instance.
// It uses the source node, destination node, relation kind, file path, and
// line number, accepted argument range, and import/re-export alias for graph
// deduplication and index matching.
func EdgeKeyOf(e *Edge) EdgeKey {
	argCount := ""
	if e != nil && e.ArgCount != nil {
		argCount = e.ArgCount.String()
	}
	return EdgeKey{From: e.From, To: e.To, Kind: e.Kind, FilePath: e.SourceFile, Line: e.Line, SourceCol: e.SourceCol, ArgCount: argCount, Alias: CanonicalEdgeAlias(e), RelationIdentity: EdgeRelationIdentity(e)}
}

// NormalizedEdgeKeyOf computes the persisted key without copying evidence.
// The boolean reports whether this lightweight path is safe, not whether the
// edge is valid. A false result requires the full normalization and copy path.
func NormalizedEdgeKeyOf(e *Edge) (EdgeKey, bool) {
	if e == nil {
		return EdgeKey{}, false
	}
	if e.Kind == EdgeArgOf && (!pureEdgeKeyValue(e.Meta[MetaArgIndex]) || !pureEdgeKeyValue(e.Meta[MetaArgumentName])) {
		return EdgeKey{}, false
	}
	view := *e
	// Strict target decoding preserves successful input ID bytes; failures also
	// leave To unchanged. This key-only projection does not validate targets.
	NormalizeEdgeLocation(&view)
	return EdgeKeyOf(&view), true
}

// pureEdgeKeyValue excludes formatting callbacks that could mutate another
// identity slot before it is read. Those values need the original Meta snapshot.
func pureEdgeKeyValue(value any) bool {
	switch value.(type) {
	case nil, string, bool, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64, uintptr, float32, float64, json.Number:
		return true
	default:
		return false
	}
}

// EdgeRelationIdentity returns the identity-bearing slots of structured relations
// and distinct source call occurrences that share one enclosing expression span.
func EdgeRelationIdentity(edge *Edge) string {
	if edge == nil {
		return ""
	}
	switch edge.Kind {
	case EdgeCalls:
		if occurrence := dataflowMetaValue(edge.Meta, MetaOccurrenceID); occurrence != "" {
			return "call:" + occurrence
		}
		return ""
	case EdgeArgOf:
		identity := "argument:" + dataflowMetaValue(edge.Meta, MetaArgIndex)
		if name := dataflowMetaValue(edge.Meta, MetaArgumentName); name != "" {
			identity += ":name:" + name
		}
		return identity
	case EdgeReturns:
		return "return:" + edgeMetaPosition(edge.Meta)
	case EdgeTypeCandidate:
		role, _ := edge.Meta[MetaTypeCandidateRole].(string)
		if role == "" {
			role = string(TypeCandidateValue)
		}
		if role == string(TypeCandidateReturn) {
			return "candidate:" + role + ":" + edgeMetaPosition(edge.Meta)
		}
		return "candidate:" + role
	default:
		return ""
	}
}

// DataflowEdgeIdentity returns the binding identity for a dataflow relation.
// It keeps call-site, slot, and storage bindings distinct during query-time
// overlay merging without changing the persisted structural edge key.
func DataflowEdgeIdentity(edge *Edge) string {
	if edge == nil {
		return ""
	}
	fact := DataflowFactFromEdge(edge)
	if edge.Kind != EdgeValueFlow && edge.Kind != EdgeArgOf && edge.Kind != EdgeReturnsTo && edge.Kind != EdgeReads && edge.Kind != EdgeWrites {
		return ""
	}
	meta := edge.Meta
	parts := []string{
		fact.CallerCallable, fact.CallSiteID, fact.OccurrenceID,
		dataflowMetaValue(meta, MetaArgIndex), dataflowMetaValue(meta, MetaReturnPosition),
		dataflowMetaValue(meta, MetaSemanticCategory), dataflowMetaValue(meta, MetaMemoryLocation),
		dataflowMetaValue(meta, MetaFieldPath), dataflowMetaValue(meta, MetaContainerKey),
	}
	if name := dataflowMetaValue(meta, MetaArgumentName); name != "" {
		parts = append(parts, "keyword:"+name)
	}
	if strings.Trim(strings.Join(parts, "\x00"), "\x00") == "" {
		return ""
	}
	return strings.Join(parts, "\x00")
}

// EdgeStructuralIdentity returns the persisted topology identity of an edge.
// Binding metadata is intentionally excluded so base and enriched projections
// can decide whether they describe the same structural fact.
func EdgeStructuralIdentity(edge *Edge) string {
	if edge == nil {
		return ""
	}
	key := EdgeKeyOf(edge)
	// Query overlays compare topology first, then their explicit binding identity.
	if edge.Kind == EdgeArgOf {
		key.RelationIdentity = ""
	}
	parts := []string{key.From, key.To, string(key.Kind), key.FilePath,
		fmt.Sprint(key.Line), fmt.Sprint(key.SourceCol), key.ArgCount,
		key.Alias, key.RelationIdentity}
	return strings.Join(parts, "\x00")
}

// EdgeOverlayIdentity extends structural identity with dataflow bindings when
// present. It keeps distinct call sites and argument slots separate in an
// enriched query projection.
func EdgeOverlayIdentity(edge *Edge) string {
	structural := EdgeStructuralIdentity(edge)
	binding := DataflowEdgeIdentity(edge)
	if binding == "" {
		return structural
	}
	return structural + "\x00" + binding
}

// EdgeOverlayConflict reports whether two edges represent one mergeable fact.
// An unbound structural edge conflicts with any enriched binding for that
// structure because the base fact already owns the topology; two distinct
// bindings remain separate call-site evidence.
func EdgeOverlayConflict(left, right *Edge) bool {
	if left == nil || right == nil {
		return false
	}
	if EdgeStructuralIdentity(left) != EdgeStructuralIdentity(right) {
		return false
	}
	leftBinding, rightBinding := DataflowEdgeIdentity(left), DataflowEdgeIdentity(right)
	return leftBinding == "" || rightBinding == "" || leftBinding == rightBinding
}

func dataflowMetaValue(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	value, ok := meta[key]
	if !ok {
		return ""
	}
	return fmt.Sprint(value)
}

func edgeMetaPosition(meta map[string]any) string {
	if meta == nil {
		return "0"
	}
	switch value := meta[MetaReturnPosition].(type) {
	case int:
		return fmt.Sprint(value)
	case int64:
		return fmt.Sprint(value)
	case float64:
		return fmt.Sprint(int(value))
	default:
		return "0"
	}
}

// CanonicalEdgeAlias returns the identity-bearing alias for persisted edges.
// Edge aliases remain evidence fields but do not participate in edge identity.
func CanonicalEdgeAlias(e *Edge) string {
	return ""
}
