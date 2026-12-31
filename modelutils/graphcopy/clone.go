// Package graphcopy provides independent copies of parser graph models.
package graphcopy

import (
	"reflect"

	"github.com/winezer0/parser/basetypes"
)

// CloneEdge returns an independently mutable copy of an edge.
func CloneEdge(edge *basetypes.Edge) *basetypes.Edge {
	if edge == nil {
		return nil
	}
	cloned := *edge
	cloned.UnresolvedSource = edge.UnresolvedSource.Clone()
	cloned.UnresolvedTarget = edge.UnresolvedTarget.Clone()
	cloned.SyntheticTarget = edge.SyntheticTarget.Clone()
	if edge.ArgCount != nil {
		argCount := *edge.ArgCount
		if edge.ArgCount.Max != nil {
			max := *edge.ArgCount.Max
			argCount.Max = &max
		}
		cloned.ArgCount = &argCount
	}
	cloned.Vias = append([]string(nil), edge.Vias...)
	cloned.Meta = CloneMeta(edge.Meta)
	return &cloned
}

// CloneMeta detaches metadata containers and keeps sibling ownership independent.
// Only references to active ancestors reuse a clone, so cycles terminate without
// retaining aliases between completed sibling fields. Named types are preserved.
// Unexported fields, map keys and opaque values remain outside this contract.
func CloneMeta(value map[string]any) map[string]any {
	return cloneMetadataMap(value, nil)
}

// cloneMetadataMap uses ordinary map operations on the common graph metadata path.
func cloneMetadataMap(value map[string]any, parent *metadataAncestor) map[string]any {
	if value == nil {
		return nil
	}
	identity := metadataIdentity{reference: reflect.ValueOf(value)}
	if cloned, ok := findMetadataAncestor(parent, identity); ok {
		return cloned.Interface().(map[string]any)
	}
	cloned := make(map[string]any, len(value))
	var ancestor *metadataAncestor
	for key, child := range value {
		if leaf, ok := cloneMetadataLeaf(child); ok {
			cloned[key] = leaf
			continue
		}
		if ancestor == nil {
			ancestor = &metadataAncestor{identity: identity, cloned: reflect.ValueOf(cloned), parent: parent}
		}
		cloned[key] = cloneMetadataValue(child, ancestor)
	}
	return cloned
}

// cloneMetadataLeaf copies values that cannot reference an ancestor without allocating traversal state.
func cloneMetadataLeaf(value any) (any, bool) {
	if basetypes.IsFrozenValueFlowDiagnostics(value) || basetypes.IsFrozenCandidateExclusions(value) {
		return value, true
	}
	switch typed := value.(type) {
	case nil, string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, uintptr, float32, float64:
		return value, true
	case []string:
		if typed == nil {
			return []string(nil), true
		}
		cloned := make([]string, len(typed))
		copy(cloned, typed)
		return cloned, true
	case map[string]string:
		if typed == nil {
			return map[string]string(nil), true
		}
		cloned := make(map[string]string, len(typed))
		for key, child := range typed {
			cloned[key] = child
		}
		return cloned, true
	case []basetypes.CandidateEvidence:
		if typed == nil {
			return []basetypes.CandidateEvidence(nil), true
		}
		// Retain the local fast path; candidate support fields are scalar values.
		cloned := make([]basetypes.CandidateEvidence, len(typed))
		copy(cloned, typed)
		for index := range cloned {
			if typed[index].Supports != nil {
				cloned[index].Supports = make([]basetypes.CandidateSupport, len(typed[index].Supports))
				copy(cloned[index].Supports, typed[index].Supports)
			}
		}
		return cloned, true
	default:
		return nil, false
	}
}

// cloneMetadataValue copies common recursive containers or delegates named types to reflection.
func cloneMetadataValue(value any, parent *metadataAncestor) any {
	if leaf, ok := cloneMetadataLeaf(value); ok {
		return leaf
	}
	switch typed := value.(type) {
	case map[string]any:
		return cloneMetadataMap(typed, parent)
	case []any:
		return cloneMetadataValues(typed, parent)
	default:
		return cloneMetadataReflect(reflect.ValueOf(value), parent).Interface()
	}
}

// cloneMetadataValues preserves interface-slice cycles without sharing sibling copies.
func cloneMetadataValues(value []any, parent *metadataAncestor) []any {
	if value == nil {
		return nil
	}
	identity := metadataSliceIdentity(reflect.ValueOf(value))
	if cloned, ok := findMetadataAncestor(parent, identity); ok {
		return cloned.Interface().([]any)
	}
	cloned := make([]any, len(value))
	ancestor := metadataAncestor{identity: identity, cloned: reflect.ValueOf(cloned), parent: parent}
	for index, child := range value {
		cloned[index] = cloneMetadataValue(child, &ancestor)
	}
	return cloned
}
