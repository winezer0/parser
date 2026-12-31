package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

// recordPhpOpaqueCallEffects keeps possible mutation of actual call-produced object or resource values.
func (w *phpFlowWalker) recordPhpOpaqueCallEffects(call *tsitter.Node, target basetypes.ToNode, line, col int) {
	if w.mode != phpFlowFull || call == nil {
		return
	}
	args := call.ChildByFieldName("arguments")
	var inputs []string
	var outputs []tsemitter.MutableCallArgument
	receiver := call.ChildByFieldName(sourceAccessObject)
	inputs = append(inputs, w.exprSources(receiver)...)
	for index := 0; args != nil && index < int(args.NamedChildCount()); index++ {
		arg := args.NamedChild(index)
		inputs = append(inputs, w.exprSources(arg)...)
		value := phpOpaqueArgumentValue(arg)
		object := w.phpPossibleOpaqueObject(value)
		if object == "" {
			continue
		}
		outputs = append(outputs, tsemitter.MutableCallArgument{Position: basetypes.ParameterIndexFromZeroBased(index), SummarizePriorContents: true, Access: tsemitter.LocationAccess{
			Node: value, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
			Location: valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Field: basetypes.ContentStorageField},
		}})
	}
	w.recordPhpOpaqueReceiver(target, receiver, inputs, line, col)
	if len(outputs) == 0 {
		return
	}
	w.locationValues().OpaqueCallEffects(basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target,
		CallLine: line, CallCol: col}, outputs, inputs)
}

// phpOpaqueArgumentValue unwraps only argument syntax with a single actual expression.
func phpOpaqueArgumentValue(node *tsitter.Node) *tsitter.Node {
	for node != nil && (node.Type() == "argument" || node.Type() == "parenthesized_expression") {
		if node.NamedChildCount() != 1 {
			return nil
		}
		node = node.NamedChild(0)
	}
	return node
}

// phpOpaqueContentReads exposes prior possible mutations at the actual later argument or value use.
func (w *phpFlowWalker) phpOpaqueContentReads(node *tsitter.Node) []string {
	if w.mode != phpFlowFull {
		return nil
	}
	value := phpOpaqueArgumentValue(node)
	object := w.phpPossibleOpaqueObject(value)
	if object == "" {
		return nil
	}
	access := tsemitter.LocationAccess{Node: value, OwnerID: w.ownerID,
		Location: valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Field: basetypes.ContentStorageField}}
	if len(w.locationValues().State.Read(access.Location)) == 0 && !w.locationValues().HasActiveLoop() {
		return nil
	}
	return []string{w.locationValues().Read(access)}
}

// phpPossibleOpaqueObject includes parameters whose runtime value may be an object or resource.
func (w *phpFlowWalker) phpPossibleOpaqueObject(value *tsitter.Node) string {
	object := w.locationObject(value)
	if object == "" {
		return ""
	}
	if w.opaqueObjects[object] || w.em.Result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		return object
	}
	return ""
}
