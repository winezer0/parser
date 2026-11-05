package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/cnative"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// recordCCallEffects selects actual pointer arguments for shared opaque content propagation.
func (w *cFlowWalker) recordCCallEffects(call *sitter.Node, target basetypes.ToNode) {
	if w.mode != cFlowFull || call == nil {
		return
	}
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	var inputs []string
	var outputs []tsemitter.MutableCallArgument
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		inputs = append(inputs, w.exprSources(arg)...)
		value := arg
		for value != nil && value.Type() == "parenthesized_expression" && value.NamedChildCount() == 1 {
			value = value.NamedChild(0)
		}
		address := value != nil && value.Type() == sourceAccessPointerExpression && strings.HasPrefix(strings.TrimSpace(value.Content(w.src)), "&")
		if address {
			value = value.ChildByFieldName(sourceAccessArgument)
			for value != nil && value.Type() == "parenthesized_expression" && value.NamedChildCount() == 1 {
				value = value.NamedChild(0)
			}
			indirections := 0
			for value != nil && value.Type() == sourceAccessPointerExpression && strings.HasPrefix(strings.TrimSpace(value.Content(w.src)), "*") {
				indirections++
				value = value.ChildByFieldName(sourceAccessArgument)
			}
			if indirections > 1 {
				w.cUnknownMutableTarget(arg)
			}
			if value != nil && (value.Type() == operationSyntaxSubscriptExpression || value.Type() == operationSyntaxFieldExpression) {
				value = value.ChildByFieldName(sourceAccessArgument)
			}
		}
		if candidates := cnative.OffsetPointerOperands(value, w.src); len(candidates) > 0 {
			value = w.cOffsetPointer(candidates)
		}
		if value == nil || value.Type() != cLocationIdentifier {
			if address {
				w.cUnknownMutableTarget(arg)
			}
			continue
		}
		binding := w.tenv.resolve(w.ownerID, value.Content(w.src), value)
		if binding == nil || (!address && !sitter.ContainsNamedType(binding.declarator, cLocationPointer) && !sitter.ContainsNamedType(binding.declarator, cLocationArray)) {
			if address && binding == nil && cFunctionValue(w.em.Result, value, value.Content(w.src)) == nil {
				w.cUnknownMutableTarget(arg)
			}
			continue
		}
		object := w.locationObject(value)
		if object == "" {
			if address {
				w.cUnknownMutableTarget(arg)
			}
			continue
		}
		outputs = append(outputs, tsemitter.MutableCallArgument{Position: basetypes.ParameterIndexFromZeroBased(i),
			Access: tsemitter.LocationAccess{Node: arg, OwnerID: w.ownerID, Conditional: cConditionalLocation(call),
				Location: valueflow.Location{OwnerID: w.ownerID, ObjectID: object, Field: basetypes.ContentStorageField}}})
	}
	at := cPosition(call)
	w.locationValues().OpaqueCallEffects(basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target,
		CallLine: at.Line, CallCol: at.Column}, outputs, inputs)
}

// cOffsetPointer selects a lexical pointer or array from native pointer arithmetic.
func (w *cFlowWalker) cOffsetPointer(candidates []*sitter.Node) *sitter.Node {
	var selected *sitter.Node
	for _, candidate := range candidates {
		binding := w.tenv.resolve(w.ownerID, candidate.Content(w.src), candidate)
		if binding == nil || (!sitter.ContainsNamedType(binding.declarator, cLocationPointer) && !sitter.ContainsNamedType(binding.declarator, cLocationArray)) {
			continue
		}
		if selected != nil {
			return nil
		}
		selected = candidate
	}
	return selected
}

// cUnknownMutableTarget keeps an unresolved address at the actual argument position.
func (w *cFlowWalker) cUnknownMutableTarget(node *sitter.Node) {
	at := cPosition(node)
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueDefinitionMissing,
		FilePath: w.filePath, Symbol: w.ownerID, NodeID: w.ownerID, Line: at.Line, Column: at.Column, Count: 1})
}

// cOpaqueContentReads exposes earlier possible writes to the actual pointer or array object.
func (w *cFlowWalker) cOpaqueContentReads(node *sitter.Node) []string {
	for node != nil && node.Type() == "parenthesized_expression" && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	if w.mode != cFlowFull || node == nil || node.Type() != cLocationIdentifier {
		return nil
	}
	object := w.locationObject(node)
	if object == "" {
		return nil
	}
	access := tsemitter.LocationAccess{Node: node, OwnerID: w.ownerID,
		Location: valueflow.Location{OwnerID: w.ownerID, ObjectID: object, Field: basetypes.ContentStorageField}}
	if len(w.locationValues().State.Read(access.Location)) == 0 {
		return nil
	}
	return []string{w.locationValues().Read(access)}
}
