package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

// recordRsMutableCall keeps possible writes through actual mutable borrows as bounded candidates.
func (w *rsFlowWalker) recordRsMutableCall(call *tsitter.Node, target basetypes.ToNode) {
	if w.mode != rsFlowFull || call == nil {
		return
	}
	arguments := call.ChildByFieldName("arguments")
	if arguments == nil {
		return
	}
	var inputs []string
	var outputs []tsemitter.MutableCallArgument
	function := rustCallFunction(call)
	method := function != nil && function.Type() == operationSyntaxFieldExpression
	if method {
		inputs = append(inputs, w.exprSources(function.ChildByFieldName(operationValueField))...)
	}
	for index := 0; index < int(arguments.NamedChildCount()); index++ {
		argument := arguments.NamedChild(index)
		inputs = append(inputs, w.exprSources(argument)...)
		borrow := rsUnwrapParentheses(argument)
		object := ""
		if sourceReferenceMode(borrow, w.src) == basetypes.ReferenceReadWrite {
			object = w.rsMutableArgumentObject(borrow.ChildByFieldName(operationValueField))
		} else if binding := w.locationBinding(borrow); w.locationKinds[binding] == rsLocationMutableBorrow {
			object = w.rsMutableContentObject(binding)
		} else {
			continue
		}
		if object == "" {
			w.rsUnknownMutableTarget(argument)
			continue
		}
		position := basetypes.ParameterIndexFromZeroBased(index)
		if method {
			position++
		}
		outputs = append(outputs, tsemitter.MutableCallArgument{Position: position, Access: tsemitter.LocationAccess{
			Node: argument, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
			Location: valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Field: basetypes.ContentStorageField},
		}})
	}
	if len(outputs) == 0 {
		return
	}
	at := rustPosition(call)
	w.locationValues().OpaqueCallEffects(basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target,
		CallLine: at.Line, CallCol: at.Column}, outputs, inputs)
}

// rsUnknownMutableTarget attributes an unproven writable object to its actual syntax.
func (w *rsFlowWalker) rsUnknownMutableTarget(node *tsitter.Node) {
	if w.mode != rsFlowFull || node == nil {
		return
	}
	at := rustPosition(node)
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueDefinitionMissing,
		FilePath: w.em.FilePath, Symbol: w.ownerID, NodeID: w.ownerID, Line: at.Line, Column: at.Column, Count: 1})
}

// rsMutableArgumentObject conservatively retains the actual root of a borrowed field or slice.
func (w *rsFlowWalker) rsMutableArgumentObject(node *tsitter.Node) string {
	for node != nil {
		switch node.Type() {
		case operationSyntaxParenthesizedValue:
			node = rsUnwrapParentheses(node)
		case operationSyntaxFieldExpression:
			node = node.ChildByFieldName(operationValueField)
		case operationSyntaxIndexExpression:
			if node.NamedChildCount() == 0 {
				return ""
			}
			node = node.NamedChild(0)
		case operationSyntaxUnaryExpression:
			if node.ChildCount() < 2 || node.Child(0).Type() != "*" || node.NamedChildCount() != 1 {
				return ""
			}
			binding := w.locationBinding(rsUnwrapParentheses(node.NamedChild(0)))
			if !rsIsBorrow(w.locationKinds[binding]) {
				return ""
			}
			node = rsUnwrapParentheses(node.NamedChild(0))
		default:
			return w.rsMutableContentObject(w.locationBinding(node))
		}
	}
	return ""
}

// rsMutableContentObject uses a conservative slice root only for opaque content effects.
func (w *rsFlowWalker) rsMutableContentObject(binding string) string {
	if root := w.locationContentRoots[binding]; root != "" {
		return root
	}
	return w.locationValues().ObjectID(binding)
}

// rsUnwrapParentheses follows only transparent syntax with one actual value.
func rsUnwrapParentheses(node *tsitter.Node) *tsitter.Node {
	for node != nil && node.Type() == operationSyntaxParenthesizedValue {
		if node.NamedChildCount() != 1 {
			return nil
		}
		node = node.NamedChild(0)
	}
	return node
}

// rsMutableContentRead observes prior possible mutable-call writes at the actual later value use.
func (w *rsFlowWalker) rsMutableContentRead(node *tsitter.Node) []string {
	if w.mode != rsFlowFull || node == nil || node.Type() != rsLocationIdentifier {
		return nil
	}
	object := w.rsMutableContentObject(w.locationBinding(node))
	if object == "" {
		return nil
	}
	access := tsemitter.LocationAccess{Node: node, OwnerID: w.ownerID,
		Location: valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Field: basetypes.ContentStorageField}}
	if len(w.locationValues().State.Read(access.Location)) == 0 {
		return nil
	}
	return []string{w.locationValues().Read(access)}
}
