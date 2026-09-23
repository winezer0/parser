package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *cppFlowWalker) handleDeclaration(node *sitter.Node) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != "init_declarator" {
			continue
		}
		declarator := child.ChildByFieldName("declarator")
		if declarator == nil {
			continue
		}
		valueNode := child.ChildByFieldName("value")
		if declarator.Type() != "identifier" {
			continue
		}
		name := declarator.Content(w.src)
		if name == "" {
			continue
		}
		line := int(declarator.StartPoint().Row) + 1
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(declarator.StartPoint().Column))
		sources := w.flowSources(valueNode)
		for _, srcID := range sources {
			w.emitCppAssignment(srcID, localID, line)
		}
		if w.mode == cppFlowBase {
			w.recordCppCallResult(valueNode, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		if valueNode != nil {
			if receiverType := w.resolveExprType(valueNode); receiverType != "" {
				w.scope.types[name] = receiverType
			}
		}
	}
}

func (w *cppFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	line := int(left.StartPoint().Row) + 1
	if left.Type() == "identifier" {
		name := left.Content(w.src)
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		sources := w.flowSources(right)
		for _, srcID := range sources {
			w.emitCppAssignment(srcID, localID, line)
		}
		if w.mode == cppFlowBase {
			w.recordCppCallResult(right, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		if receiverType := w.resolveExprType(right); receiverType != "" {
			w.scope.types[name] = receiverType
		}
		return
	}
	if left.Type() == "field_expression" {
		if w.mode == cppFlowFull {
			w.emitMemberWrite(left)
		}
	}
}

func (w *cppFlowWalker) handleCall(node *sitter.Node) {
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := cppCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	calleeID := w.em.ToNodeID(callee)
	if w.mode == cppFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeID, line) {
		return
	}
	if w.mode == cppFlowBase && w.facts != nil {
		fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: callee, CallLine: line, BaseComplete: true}
		for i := 0; i < int(args.NamedChildCount()); i++ {
			for _, srcID := range w.flowSources(args.NamedChild(i)) {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}})
			}
		}
		w.facts.AddCall(fact)
		return
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		sources := w.flowSources(arg)
		for _, srcID := range sources {
			edge := w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: callee, Kind: basetypes.EdgeArgOf, Line: line, Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}})
			w.em.Result.AddEdge(edge)
		}
	}
}

func (w *cppFlowWalker) handleMemberRead(node *sitter.Node) {
	if !cppIsReadableMemberAccess(node) {
		return
	}
	w.emitMemberRead(node)
}

func (w *cppFlowWalker) handleMemberWrite(node *sitter.Node) {
	if !cppIsWritableMemberAccess(node) {
		return
	}
	w.emitMemberWrite(node)
}

func (w *cppFlowWalker) handleReturnStatement(node *sitter.Node) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		value := node.NamedChild(i)
		if value == nil {
			continue
		}
		line := int(node.StartPoint().Row) + 1
		sources := w.flowSources(value)
		if w.mode == cppFlowBase && len(sources) == 0 && value.Type() == "call_expression" {
			if functionNode := value.ChildByFieldName("function"); functionNode != nil {
				callee := cppCallTarget(functionNode, w.src)
				if callee.Name != "" || callee.ID != "" {
					sources = []string{w.em.ToNodeID(callee)}
				}
			}
		}
		for _, srcID := range sources {
			if srcID == "" {
				continue
			}
			kind := basetypes.EdgeValueFlow
			if value.Type() == "call_expression" {
				kind = basetypes.EdgeReturnsTo
			}
			if w.mode == cppFlowBase && w.facts != nil {
				w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: kind})
				continue
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: basetypes.ToNodeFromID(w.ownerID), Kind: kind,
				SourceFile: w.filePath, Line: line,
			}))
		}
	}
}

func (w *cppFlowWalker) handleUpdateExpression(node *sitter.Node) {
	if w.mode != cppFlowFull {
		return
	}
	if node == nil || node.Type() != "update_expression" {
		return
	}
	argument := node.ChildByFieldName("argument")
	if argument == nil {
		return
	}
	if argument.Type() == "field_expression" {
		w.emitMemberRead(argument)
		w.emitMemberWrite(argument)
	} else if argument.Type() == "identifier" {
		name := argument.Content(w.src)
		line := int(argument.StartPoint().Row) + 1
		for _, srcID := range w.exprSources(argument) {
			localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(argument.StartPoint().Column))
			w.emitValueFlow(srcID, localID, line)
		}
	}
}

func (w *cppFlowWalker) emitMemberRead(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeReads, Line: line, Meta: map[string]any{basetypes.MetaReceiverType: receiverType}})
	w.em.Result.AddEdge(edge)
}

func (w *cppFlowWalker) emitMemberWrite(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeWrites, Line: line, Meta: map[string]any{basetypes.MetaReceiverType: receiverType}})
	w.em.Result.AddEdge(edge)
}
