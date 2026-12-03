package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	goChannelMessageField = "$channel_message"
)

// channelLocation preserves channel allocation identity across an immediately spawned closure.
func (w *goFlowWalker) channelLocation(node *sitter.Node) (valueflow.Location, bool) {
	object, ok := w.objectBinding(node)
	if !ok {
		return valueflow.Location{}, false
	}
	if w.channelOwner == "" {
		w.channelOwner = w.ownerID
	}
	if w.channelReads == nil {
		w.channelReads = map[string][]string{}
	}
	return valueflow.Location{ObjectID: object.id, OwnerID: w.channelOwner, Field: goChannelMessageField}, true
}

// sendChannelValue records actual sent values as uncertain message alternatives.
func (w *goFlowWalker) sendChannelValue(node *sitter.Node) {
	location, ok := w.channelLocation(node.ChildByFieldName("channel"))
	if !ok {
		return
	}
	value := w.accessValueNode(node, basetypes.ValueAccessWrite, location)
	binding := basetypes.ValueBinding{ObjectID: location.ObjectID, OwnerID: w.ownerID, Field: location.Field, Access: basetypes.ValueAccessWrite, Candidate: true, Assumption: basetypes.ValueAssumptionAsync}
	for _, source := range w.exprSources(node.ChildByFieldName("value")) {
		w.emitAccessValue(source, value, node, binding)
	}
	w.memoryState().Write(location, []valueflow.Value{{ID: value, Candidate: true}}, true)
	if w.ownerID == location.OwnerID {
		if object, ok := w.objectBinding(node.ChildByFieldName("value")); ok && object.reference {
			target := valueflow.Location{ObjectID: object.id, OwnerID: w.ownerID, AliasGroup: object.aliasGroup, Candidate: true}
			w.memory.BindReference(location, target, true)
		}
	}
	for _, read := range w.channelReads[location.ObjectID] {
		binding.Access = basetypes.ValueAccessRead
		w.emitAccessValue(value, read, node, binding)
	}
	w.reportMemoryBudget(node)
}

// receiveChannelValue binds an actual receive result to this channel's possible messages.
func (w *goFlowWalker) receiveChannelValue(node *sitter.Node) ([]string, bool) {
	operator := node.ChildByFieldName("operator")
	if operator == nil || operator.Content(w.src) != "<-" {
		return nil, false
	}
	location, ok := w.channelLocation(node.ChildByFieldName("operand"))
	if !ok {
		return nil, false
	}
	result := w.accessValueNode(node, basetypes.ValueAccessRead, location)
	binding := basetypes.ValueBinding{ObjectID: location.ObjectID, OwnerID: w.ownerID, Field: location.Field, Access: basetypes.ValueAccessRead, Candidate: true, Assumption: basetypes.ValueAssumptionAsync}
	for _, value := range w.memoryState().Read(location) {
		w.emitAccessValue(value.ID, result, node, binding)
	}
	if len(w.channelReads[location.ObjectID]) < w.em.AsyncBindingLimit {
		w.channelReads[location.ObjectID] = append(w.channelReads[location.ObjectID], result)
	} else {
		w.reportValueBudget(node)
	}
	w.reportMemoryBudget(node)
	return []string{result}, true
}

// walkSpawn analyzes only the actual immediately spawned literal with captured lexical bindings.
func (w *goFlowWalker) walkSpawn(node *sitter.Node) {
	call := node.NamedChild(0)
	if call == nil || call.Type() != "call_expression" {
		return
	}
	w.handleCall(call, nil, true)
	literal := w.boundClosureLiteral(call.ChildByFieldName("function"))
	if literal == nil {
		return
	}
	if w.asyncDepth >= w.em.AsyncBindingLimit {
		w.reportValueBudget(node)
		return
	}
	w.memoryState()
	if w.channelOwner == "" {
		w.channelOwner = w.ownerID
	}
	if w.channelReads == nil {
		w.channelReads = map[string][]string{}
	}
	child := *w
	child.scope = w.scope.clone()
	child.ownerID = w.literalCallableID(literal)
	child.asyncDepth++
	w.bindSpawnArguments(&child, call)
	child.controlDepth++
	child.walk(literal.ChildByFieldName("body"))
}

// bindSpawnArguments carries actual channel references and scalar candidates into closure parameters.
func (w *goFlowWalker) bindSpawnArguments(child *goFlowWalker, call *sitter.Node) {
	arguments := call.ChildByFieldName("arguments")
	if arguments == nil || w.em.Result.FileFactIndex == nil {
		return
	}
	for _, parameter := range w.em.Result.FileFactIndex.ParamsByOwners()[child.ownerID] {
		position, ok := parameter.Meta[basetypes.MetaPosition].(int)
		if !ok || position <= 0 || position > int(arguments.NamedChildCount()) {
			continue
		}
		argument := arguments.NamedChild(position - 1)
		key := child.storageKeyAt(parameter.Name, basetypes.LexicalPosition{Line: parameter.StartLine, Column: parameter.StartCol})
		child.scope.bindings[key] = []string{parameter.ID}
		if object, bound := w.objectBinding(argument); bound {
			child.objects[parameter.ID] = object
		}
		binding := basetypes.ValueBinding{ObjectID: parameter.ID, OwnerID: child.ownerID, Candidate: true, Assumption: basetypes.ValueAssumptionAsync}
		for _, source := range w.exprSources(argument) {
			w.emitAccessValue(source, parameter.ID, call, binding)
		}
	}
}
