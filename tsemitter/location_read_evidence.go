package tsemitter

import "github.com/winezer0/parser/basetypes"

// refineReadEvidence replaces stale earlier-stage proof only for the same actual read occurrence.
func (values *LocationValues) refineReadEvidence(result, assumption string) {
	changed := false
	for _, edge := range values.emitter.Result.Edges {
		if edge.To != result || edge.Kind != basetypes.EdgeValueFlow || edge.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessRead || edge.Meta[basetypes.MetaCandidate] == true {
			continue
		}
		edge.Meta[basetypes.MetaCandidate] = true
		edge.Meta[basetypes.MetaValueProof] = basetypes.ValueProofCandidate
		edge.Meta[basetypes.MetaValueAssumption] = assumption
		changed = true
	}
	if changed {
		values.emitter.Result.ReplaceEdges(values.emitter.Result.Edges)
	}
}
