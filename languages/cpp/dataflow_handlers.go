package cpp

import (
	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *cppFlowWalker) handleDeclaration(node *sitter.Node) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == cppLocationArray {
			w.bindUninitializedArray(child)
			continue
		}
		if child == nil || child.Type() != "init_declarator" {
			continue
		}
		declarator := child.ChildByFieldName("declarator")
		if declarator == nil {
			continue
		}
		valueNode := child.ChildByFieldName("value")
		storageDeclarator := declarator
		declarator = cpplexical.DeclaratorIdentifier(declarator)
		if declarator == nil {
			continue
		}
		name := declarator.Content(w.src)
		if name == "" {
			continue
		}
		line := int(declarator.StartPoint().Row) + 1
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(declarator.StartPoint().Column))
		w.bindLocationDeclaration(localID, storageDeclarator, valueNode)
		sources := w.flowSources(valueNode)
		if cppUnderlyingCallExpression(valueNode) != nil {
			sources = nil
		}
		for _, srcID := range sources {
			w.emitCppAssignment(srcID, localID, declarator)
		}
		w.recordCppCallResult(valueNode, localID, line)
		w.scope.bindings[cpplexical.Position(declarator)] = []string{localID}
	}
}

func (w *cppFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if access, ok := w.memberLocation(left); ok {
		w.writeLocationValue(access, right)
		return
	}
	line := int(left.StartPoint().Row) + 1
	if left.Type() == "identifier" {
		name := left.Content(w.src)
		if name == "" {
			return
		}
		selected := w.declarations.lookup(left, name, "")
		if selected.State != basetypes.LexicalBound && selected.State != basetypes.LexicalUninitialized {
			return
		}
		at := selected.Binding.Declaration
		localID := w.ensureLocalNode(name, at.Line, at.Column)
		w.assignLocationObject(localID, right)
		sources := w.flowSources(right)
		if cppUnderlyingCallExpression(right) != nil {
			sources = nil
		}
		for _, srcID := range sources {
			w.emitCppAssignment(srcID, localID, left)
		}
		w.recordCppCallResult(right, localID, line)
		w.scope.bindings[at] = []string{localID}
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
	callee := w.cppFlowCallTarget(node)
	if callee.Name == "" && callee.Method == "" && callee.ID == "" {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	defer w.recordCppCallEffects(node, callee)
	line := int(node.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	calleeID := w.em.ToNodeID(callee)
	if w.mode == cppFlowFull && w.facts != nil && w.facts.HasBaseCompleteCallAt(w.ownerID, calleeID, line, col) {
		return
	}
	if w.mode == cppFlowBase && w.facts != nil {
		fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: callee, CallLine: line, CallCol: col, BaseComplete: true}
		for i := 0; i < int(args.NamedChildCount()); i++ {
			arg := args.NamedChild(i)
			simple := w.flowSources(arg)
			if len(simple) == 0 && len(w.exprSources(arg)) > 0 {
				fact.BaseComplete = false
			}
			for _, srcID := range simple {
				meta := w.callMetadata(node)
				meta[basetypes.MetaArgIndex] = basetypes.ParameterIndexFromZeroBased(i)
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: meta})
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
			meta := w.callMetadata(node)
			meta[basetypes.MetaArgIndex] = basetypes.ParameterIndexFromZeroBased(i)
			edge := w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: callee, Kind: basetypes.EdgeArgOf, SourceNode: node, Meta: meta})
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

func (w *cppFlowWalker) handleReturnStatement(node *sitter.Node) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		value := node.NamedChild(i)
		if value == nil {
			continue
		}
		line := basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row)
		col := basetypes.SourceColumnFromTreeSitterColumn(value.StartPoint().Column)
		if cppUnderlyingCallExpression(value) != nil {
			w.recordCppCallResult(value, w.ownerID, line)
			continue
		}
		sources := w.flowSources(value)
		for _, srcID := range sources {
			if srcID == "" {
				continue
			}
			kind := basetypes.EdgeValueFlow
			if w.mode == cppFlowBase && w.facts != nil {
				w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: kind})
				continue
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: kind,
				SourceFile: w.filePath, Line: line, SourceCol: col,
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
			w.emitValueFlow(srcID, localID, line, basetypes.SourceColumnFromTreeSitterColumn(argument.StartPoint().Column))
		}
	}
}

func (w *cppFlowWalker) emitMemberRead(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	_, meta := w.declarations.fieldEvidence(cppFieldExpressionReceiverNode(node), receiverType)
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeReads, SourceNode: node, Meta: meta})
	w.em.Result.AddEdge(edge)
}

func (w *cppFlowWalker) emitMemberWrite(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	_, meta := w.declarations.fieldEvidence(cppFieldExpressionReceiverNode(node), receiverType)
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeWrites, SourceNode: node, Meta: meta})
	w.em.Result.AddEdge(edge)
}
