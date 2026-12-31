package jsts

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// PrepareFlowBinding builds a declaration identity for a local or parameter occurrence.
func PrepareFlowBinding(em *tsemitter.NodeEmitter, kind basetypes.NodeKind, name string, line, col int) *basetypes.Node {
	return em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: kind, Name: name,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name)})
}

// PublishFlowBinding reuses a matching declaration and attaches ownership only on first publication.
func PublishFlowBinding(em *tsemitter.NodeEmitter, ownerID string, binding *basetypes.Node, position int) string {
	existing := em.Result.NodeByID(binding.ID)
	id := em.Result.AddNode(binding)
	if id == "" {
		return ""
	}
	if existing != nil {
		setFlowParameterPosition(existing, position)
		return id
	}
	kind := basetypes.EdgeMemberOf
	if binding.Kind == basetypes.KindParam {
		kind = basetypes.EdgeParamOf
		setFlowParameterPosition(binding, position)
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: id, To: em.Result.EndpointIdentity(ownerID), Kind: kind, Line: binding.StartLine,
	}))
	return id
}

// setFlowParameterPosition fills positions only when a signature has not already supplied one.
func setFlowParameterPosition(binding *basetypes.Node, position int) {
	if binding.Kind != basetypes.KindParam || !basetypes.IsKnownParameterIndex(position) {
		return
	}
	if _, known := binding.Meta[basetypes.MetaPosition]; known {
		return
	}
	if binding.Meta == nil {
		binding.Meta = make(map[string]any)
	}
	binding.Meta[basetypes.MetaPosition] = position
}
