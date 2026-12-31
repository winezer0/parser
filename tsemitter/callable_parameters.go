package tsemitter

import "github.com/winezer0/parser/basetypes"

// RebindCallableParameters aligns named literal parameters with the actual callable selected by syntax identity.
func (emitter *NodeEmitter) RebindCallableParameters(owners map[string]string) {
	if emitter == nil || emitter.Result == nil {
		return
	}
	for _, edge := range emitter.Result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeParamOf && edge.Kind != basetypes.EdgeMemberOf {
			continue
		}
		owner := owners[edge.To]
		if owner == "" || emitter.Result.EndpointIdentity(edge.From).NodeKind != basetypes.KindParam {
			continue
		}
		target := emitter.Result.EndpointIdentity(owner)
		if target.IsResolved {
			edge.SetTargetID(emitter.ToNodeID(target))
		}
	}
}
