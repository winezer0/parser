package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

type conservativeReferenceKey struct{ owner, object string }

type conservativeReferenceIndex struct {
	bindings map[conservativeReferenceKey][]*basetypes.Node
	results  map[string]bool
}

// conservativeReferences indexes real lexical bindings without merging allocation identities.
func conservativeReferences(em *tsemitter.NodeEmitter) conservativeReferenceIndex {
	index := conservativeReferenceIndex{bindings: map[conservativeReferenceKey][]*basetypes.Node{}, results: map[string]bool{}}
	for _, edge := range em.Result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeReturnsTo && edge.Meta[basetypes.MetaReturnsToCall] == true {
			index.results[edge.To] = true
		}
	}
	for _, node := range em.Result.Nodes {
		if node == nil || node.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessBind {
			continue
		}
		owner, _ := node.Meta[basetypes.MetaCallerCallable].(string)
		object, _ := node.Meta[basetypes.MetaMemoryLocation].(string)
		if owner != "" && object != "" {
			key := conservativeReferenceKey{owner, object}
			index.bindings[key] = append(index.bindings[key], node)
		}
	}
	return index
}

// conservativeReferenceSources retains only bindings preceding this actual missing read.
func conservativeReferenceSources(read *basetypes.Node, object string, index conservativeReferenceIndex) []string {
	owner, _ := read.Meta[basetypes.MetaCallerCallable].(string)
	var sources []string
	for _, reference := range index.bindings[conservativeReferenceKey{owner, object}] {
		if reference.FilePath != read.FilePath || reference.StartLine > read.StartLine || reference.StartLine == read.StartLine && reference.StartCol >= read.StartCol {
			continue
		}
		if target, ok := reference.Meta[basetypes.MetaValueBindingTarget].(string); ok && target != "" {
			// Aggregate lexical values cannot replace a known container slot; actual opaque results may supply it.
			if read.Meta[basetypes.MetaContainerKeyState] == basetypes.ValueKeyKnown && !index.results[target] {
				continue
			}
			sources = append(sources, target)
		}
	}
	return sources
}
