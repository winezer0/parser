package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/cnative"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// recordCppCallEffects selects lexical pointer arguments without interpreting library names.
func (w *cppFlowWalker) recordCppCallEffects(call *sitter.Node, target basetypes.ToNode) {
	if w.mode != cppFlowFull || call == nil {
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
				w.cppUnknownMutableTarget(arg)
			}
			if value != nil && value.Type() == operationSyntaxFieldExpression {
				value = cppFieldExpressionReceiverNode(value)
			} else if value != nil && value.Type() == operationSyntaxSubscriptExpression {
				value = value.ChildByFieldName(sourceAccessArgument)
			}
		}
		if candidates := cnative.OffsetPointerOperands(value, w.src); len(candidates) > 0 {
			value = w.cppOffsetPointer(candidates)
		}
		if value == nil || value.Type() != cppLocationIdentifier {
			if address {
				w.cppUnknownMutableTarget(arg)
			}
			continue
		}
		selected := w.declarations.lookup(value, value.Content(w.src), "")
		if !basetypes.HasLexicalStorageBinding(selected) {
			if address && selected.Binding.Kind != basetypes.LexicalFunction {
				w.cppUnknownMutableTarget(arg)
			}
			continue
		}
		ids := w.scope.bindings[selected.Binding.Declaration]
		if len(ids) != 1 {
			if address {
				w.cppUnknownMutableTarget(arg)
			}
			continue
		}
		object := w.locationObject(value)
		if object == "" || (!address && w.locationKinds[ids[0]] != cppLocationPointerValue && !w.arrayObjects[object]) {
			if address && object == "" {
				w.cppUnknownMutableTarget(arg)
			}
			continue
		}
		outputs = append(outputs, tsemitter.MutableCallArgument{Position: basetypes.ParameterIndexFromZeroBased(i),
			Access: tsemitter.LocationAccess{Node: arg, OwnerID: w.ownerID, Conditional: cppConditionalLocation(call),
				Location: valueflow.Location{OwnerID: w.ownerID, ObjectID: object, Field: basetypes.ContentStorageField}}})
	}
	w.cppOpaqueReceiverWrite(call, inputs)
	w.locationValues().OpaqueCallEffects(basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, outputs, inputs)
}

// cppOpaqueReceiverWrite retains possible argument writes to a selected member receiver.
func (w *cppFlowWalker) cppOpaqueReceiverWrite(call *sitter.Node, inputs []string) {
	if len(inputs) == 0 {
		return
	}
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Type() != "field_expression" {
		return
	}
	receiver := fn.ChildByFieldName(sourceAccessArgument)
	object := w.locationObject(receiver)
	if object == "" {
		return
	}
	access := tsemitter.LocationAccess{Node: call, OwnerID: w.ownerID, Conditional: cppConditionalLocation(call),
		Assumption: basetypes.ValueAssumptionOpaqueOutput,
		Location:   valueflow.Location{OwnerID: w.ownerID, ObjectID: object, Field: basetypes.ContentStorageField}}
	id := w.locationValues().Write(access, inputs, true)
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow,
		FilePath: w.filePath, Symbol: w.ownerID, NodeID: id, Line: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), Count: 1})
}

// cppOffsetPointer selects an actual pointer or array from native pointer arithmetic.
func (w *cppFlowWalker) cppOffsetPointer(candidates []*sitter.Node) *sitter.Node {
	var selected *sitter.Node
	for _, candidate := range candidates {
		binding := w.declarations.lookup(candidate, candidate.Content(w.src), "")
		ids := w.scope.bindings[binding.Binding.Declaration]
		if !basetypes.HasLexicalStorageBinding(binding) || len(ids) != 1 {
			continue
		}
		object := w.locationValues().ObjectID(ids[0])
		if w.locationKinds[ids[0]] != cppLocationPointerValue && !w.arrayObjects[object] {
			continue
		}
		if selected != nil {
			return nil
		}
		selected = candidate
	}
	return selected
}

// cppUnknownMutableTarget keeps an unresolved address at the actual argument position.
func (w *cppFlowWalker) cppUnknownMutableTarget(node *sitter.Node) {
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueDefinitionMissing,
		FilePath: w.filePath, Symbol: w.ownerID, NodeID: w.ownerID, Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), Count: 1})
}

// cppOpaqueContentReads exposes earlier possible writes through the actual pointer or array.
func (w *cppFlowWalker) cppOpaqueContentReads(node *sitter.Node) []string {
	for node != nil && node.Type() == "parenthesized_expression" && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	if w.mode != cppFlowFull || node == nil || node.Type() != cppLocationIdentifier {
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
