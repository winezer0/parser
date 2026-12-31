package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// recordCSCallEffects preserves possible writes to syntax-proven arrays at their actual call site.
func (w *csFlowWalker) recordCSCallEffects(call *sitter.Node, target basetypes.ToNode) {
	if w.mode != csFlowFull || call == nil {
		return
	}
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	var outputs []tsemitter.MutableCallArgument
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := csArgumentExpression(args.NamedChild(i))
		value := arg
		for value != nil && value.Type() == "parenthesized_expression" && value.NamedChildCount() == 1 {
			value = value.NamedChild(0)
		}
		object := w.locationObject(value)
		if object == "" || !w.arrayObjects[object] {
			continue
		}
		location := w.csOpaqueArrayLocation(object)
		outputs = append(outputs, tsemitter.MutableCallArgument{Position: basetypes.ParameterIndexFromZeroBased(i),
			Access: tsemitter.LocationAccess{Node: arg, OwnerID: w.ownerID, Conditional: csConditionalLocation(call),
				Location: location}})
	}
	if len(outputs) == 0 {
		return
	}
	var inputs []string
	if receiver, _ := csharpCallMemberParts(call.ChildByFieldName("function")); receiver != nil {
		inputs = append(inputs, w.exprSources(receiver)...)
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		inputs = append(inputs, w.exprSources(csArgumentExpression(args.NamedChild(i)))...)
	}
	w.locationValues().OpaqueCallEffects(basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, outputs, inputs)
}

// csOpaqueContentReads exposes prior possible mutations only for the selected array object.
func (w *csFlowWalker) csOpaqueContentReads(node *sitter.Node) []string {
	for node != nil && node.Type() == "parenthesized_expression" && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	if w.mode != csFlowFull || node == nil || node.Type() != "identifier" {
		return nil
	}
	object := w.locationObject(node)
	if object == "" || !w.arrayObjects[object] {
		return nil
	}
	access := tsemitter.LocationAccess{Node: node, OwnerID: w.ownerID, Location: w.csOpaqueArrayLocation(object)}
	if len(w.locationValues().State.Read(access.Location)) == 0 {
		return nil
	}
	return []string{w.locationValues().Read(access)}
}

// csOpaqueArrayLocation keeps possible aliases between caller-supplied array parameters.
func (w *csFlowWalker) csOpaqueArrayLocation(object string) valueflow.Location {
	location := valueflow.Location{OwnerID: w.ownerID, ObjectID: object, Field: basetypes.ContentStorageField}
	if w.em.Result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return location
}
