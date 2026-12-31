package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaRecordArrayObject tracks syntax-proven arrays through ordinary reference bindings.
func (w *javaFlowWalker) javaRecordArrayObject(target string) {
	if w.arrayObjects == nil {
		w.arrayObjects = map[string]bool{}
	}
	w.arrayObjects[w.locationValues().ObjectID(target)] = true
}

// recordJavaCallEffects retains possible weak writes to actual receiver content and array arguments.
func (w *javaFlowWalker) recordJavaCallEffects(call *sitter.Node, target basetypes.ToNode) {
	if w.mode != javaFlowFull || call == nil {
		return
	}
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	var outputs []tsemitter.MutableCallArgument
	receiver := call.ChildByFieldName(sourceAccessObject)
	if object := w.locationObject(receiver); object != "" {
		outputs = append(outputs, tsemitter.MutableCallArgument{Receiver: true,
			Access: tsemitter.LocationAccess{Node: receiver, OwnerID: w.ownerID, Conditional: w.controlDepth > 0, Location: w.javaOpaqueArrayLocation(object)}})
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		value := arg
		for value != nil && value.Type() == "parenthesized_expression" && value.NamedChildCount() == 1 {
			value = value.NamedChild(0)
		}
		object := w.locationObject(value)
		if object == "" || !w.arrayObjects[object] {
			continue
		}
		outputs = append(outputs, tsemitter.MutableCallArgument{Position: basetypes.ParameterIndexFromZeroBased(i),
			Access: tsemitter.LocationAccess{Node: arg, OwnerID: w.ownerID, Conditional: w.controlDepth > 0, Location: w.javaOpaqueArrayLocation(object)}})
	}
	if len(outputs) == 0 {
		return
	}
	var inputs []string
	inputs = append(inputs, w.javaCallReceiverSources(call)...)
	for i := 0; i < int(args.NamedChildCount()); i++ {
		inputs = append(inputs, w.javaExprSources(args.NamedChild(i))...)
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, call)
	w.locationValues().OpaqueCallEffects(fact, outputs, inputs)
}

// javaOpaqueContentReads exposes only reaching possible writes for the selected object.
func (w *javaFlowWalker) javaOpaqueContentReads(node *sitter.Node) []string {
	for node != nil && node.Type() == "parenthesized_expression" && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	if w.mode != javaFlowFull || node == nil || node.Type() != "identifier" {
		return nil
	}
	object := w.locationObject(node)
	if object == "" {
		return nil
	}
	access := tsemitter.LocationAccess{Node: node, OwnerID: w.ownerID, Location: w.javaOpaqueArrayLocation(object)}
	if len(w.locationValues().State.Read(access.Location)) == 0 {
		return nil
	}
	return []string{w.locationValues().Read(access)}
}

// javaOpaqueArrayLocation retains possible aliasing for actual receivers and array arguments.
func (w *javaFlowWalker) javaOpaqueArrayLocation(object string) valueflow.Location {
	location := valueflow.Location{OwnerID: w.ownerID, ObjectID: object, Field: basetypes.ContentStorageField}
	if w.em.Result.EndpointIdentity(object).NodeKind == basetypes.KindParam {
		location.AliasGroup = w.ownerID
	}
	return location
}
