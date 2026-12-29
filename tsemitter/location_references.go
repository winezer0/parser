package tsemitter

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
)

// BindLocationReference records an adapter-proven reference independently of stored content.
// Empty sources invalidate a strong reference write; weak writes retain earlier possibilities.
func (values *LocationValues) BindLocationReference(access LocationAccess, source string) {
	target := valueflow.Location{ObjectID: values.ObjectID(source), OwnerID: access.OwnerID}
	values.State.BindReference(access.Location, target, access.Conditional || access.Location.Candidate)
	values.ReportBudget(access)
}

// bindLocationReadReference publishes only explicit stored references at the actual read horizon.
// Alternative targets belong to this access and never join independent allocations globally.
func (values *LocationValues) bindLocationReadReference(result string, access LocationAccess) {
	references := values.State.References(access.Location)
	if len(references) == 0 {
		return
	}
	reference := values.objectNode(result, access.OwnerID, access.Node, locationReferenceName)
	reference.Meta[basetypes.MetaValueAccess] = basetypes.ValueAccessBind
	reference.Meta[basetypes.MetaValueBindingTarget] = result
	reference.Meta[basetypes.MetaMemoryLocation] = result
	objects := make([]string, 0, len(references))
	for _, target := range references {
		objects = append(objects, target.ObjectID)
	}
	reference.Meta[basetypes.MetaValuePossibleObjects] = objects
	reference.Meta[basetypes.MetaCandidate] = true
	reference.Meta[basetypes.MetaValueProof] = basetypes.ValueProofCandidate
}
