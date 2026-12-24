package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *csFlowWalker) handleLocalDecl(node *sitter.Node) {
	if node.Type() != "local_declaration_statement" {
		return
	}
	var decl *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "variable_declaration" {
			decl = child
			break
		}
	}
	if decl == nil {
		return
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		declarator := decl.NamedChild(i)
		if declarator == nil || declarator.Type() != "variable_declarator" {
			continue
		}
		nameNode := declarator.ChildByFieldName("name")
		if nameNode == nil && declarator.NamedChildCount() > 0 {
			nameNode = declarator.NamedChild(0)
		}
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(w.src))
		if name == "" {
			continue
		}
		valueNode := declarator.ChildByFieldName("value")
		if valueNode == nil && declarator.NamedChildCount() > 1 {
			valueNode = declarator.NamedChild(1)
		}
		if valueNode == nil {
			w.scope.bindings[w.declarationFlowKey(nameNode, name)] = nil
			if typeNode := decl.ChildByFieldName("type"); typeNode != nil {
				w.scope.types[name] = normalizeCSharpTypeName(typeNode.Content(w.src))
			}
			continue
		}
		line := int(nameNode.StartPoint().Row) + 1
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column))
		sources := w.flowSources(valueNode)
		if csUnderlyingCallExpression(valueNode) != nil {
			sources = nil
		}
		for _, srcID := range sources {
			w.emitCSAssignment(srcID, localID, nameNode, sitter.ContainsNamedType(valueNode, "element_access_expression"))
		}
		w.recordCSCallResult(valueNode, localID, line)
		w.locationValues().BindConditionalObject(localID, w.locationObject(valueNode), w.ownerID, tsemitter.LocationAccess{Node: valueNode, Conditional: csConditionalLocation(valueNode)})
		w.initializeArrayLocations(localID, valueNode)
		w.scope.bindings[w.declarationFlowKey(nameNode, name)] = []string{localID}
		declared := ""
		if typeNode := decl.ChildByFieldName("type"); typeNode != nil {
			declared = normalizeCSharpTypeName(typeNode.Content(w.src))
		}
		if declared == "" || declared == "var" {
			declared = w.resolveExprType(valueNode)
		}
		w.scope.types[name] = declared
	}
}

func (w *csFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if access, ok := w.memberLocation(left); ok {
		w.writeLocationValue(access, right)
		return
	}
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		if name == "" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		previous := w.scope.bindings[w.flowBindingKey(left, name, true)]
		localID := w.selectedFlowTarget(left, name)
		if localID == "" {
			return
		}
		if len(previous) > 0 && !csConditionalLocation(left) {
			localID = w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		sources := w.flowSources(right)
		if csUnderlyingCallExpression(right) != nil {
			sources = nil
		}
		for _, srcID := range sources {
			w.emitCSAssignment(srcID, localID, left, sitter.ContainsNamedType(right, "element_access_expression"))
		}
		w.recordCSCallResult(right, localID, line)
		w.locationValues().BindConditionalObject(localID, w.locationObject(right), w.ownerID, tsemitter.LocationAccess{Node: right, Conditional: csConditionalLocation(right)})
		w.initializeArrayLocations(localID, right)
		w.scope.bindings[w.flowBindingKey(left, name, true)] = []string{localID}
		if receiverType := w.resolveExprType(right); receiverType != "" {
			w.scope.types[name] = receiverType
		}
		return
	}
	if left.Type() == "member_access_expression" {
		if w.mode != csFlowFull {
			return
		}
		fieldID, _ := w.resolveFieldAccess(left)
		if fieldID != "" {
			line := int(left.StartPoint().Row) + 1
			for _, srcID := range w.exprSources(right) {
				w.emitValueFlow(srcID, fieldID, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column), sitter.ContainsNamedType(left, "element_access_expression") || sitter.ContainsNamedType(right, "element_access_expression"))
			}
		}
	}
}

func (w *csFlowWalker) handleCall(node *sitter.Node) {
	w.refineCSCallReceiver(node)
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	calleeToNode := w.csFlowCallTarget(node)
	if calleeToNode.Name == "" && calleeToNode.ID == "" && calleeToNode.Method == "" {
		return
	}
	// semantic classification
	receiverType := ""
	if receiverNode, _ := csharpCallMemberParts(functionNode); receiverNode != nil {
		receiverType = w.resolveExprType(receiverNode)
	} else if functionNode.Type() == "identifier" {
		if context, production := w.lexicalContext(); !production || context.lookup(functionNode, functionNode.Content(w.src), "").State == basetypes.LexicalBound {
			receiverType = w.ownerReceiver
		}
	}
	cs := classifyCSharpCall(functionNode, w.src, receiverType)
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	calleeID := calleeToNode.ID
	if calleeID == "" {
		calleeID = w.em.ToNodeID(calleeToNode)
	}
	w.recordCSCallEffects(node, calleeToNode)
	if w.mode == csFlowFull && w.facts != nil && w.facts.HasBaseCompleteCallAt(w.ownerID, calleeID, line, col) {
		return
	}
	if w.mode == csFlowBase && w.facts != nil {
		fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeToNode, CallLine: line, CallCol: col, BaseComplete: true, Semantic: basetypes.FlowSemanticFact{Category: cs.category, Helper: cs.helper}}
		for i := 0; i < int(args.NamedChildCount()); i++ {
			arg := csArgumentExpression(args.NamedChild(i))
			simple := w.flowSources(arg)
			if len(simple) == 0 && (len(w.exprSources(arg)) > 0 || w.uncertainStorageArgument(arg) != "") {
				fact.BaseComplete = false
			}
			for _, srcID := range simple {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i), basetypes.MetaSemanticCategory: cs.category, basetypes.MetaHelper: cs.helper}})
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
		sources := w.flowSources(csArgumentExpression(arg))
		uncertainStorage := w.uncertainStorageArgument(csArgumentExpression(arg))
		if len(sources) == 0 && uncertainStorage != "" {
			sources = []string{uncertainStorage}
		}
		for _, srcID := range sources {
			meta := map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}
			if uncertainStorage != "" {
				meta[basetypes.MetaCandidate] = true
				meta[basetypes.MetaValueProof] = basetypes.ValueProofCandidate
				meta[basetypes.MetaValueAssumption] = basetypes.ValueAssumptionMayAlias
			}
			if sitter.ContainsNamedType(csArgumentExpression(arg), "element_access_expression") {
				meta[basetypes.MetaCandidate] = true
			}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
			}
			fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeToNode, CallLine: line, CallCol: col,
				ArgumentFacts: []basetypes.CallArgumentFact{{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: meta}}}
			materializeCSCallFact(fact, w.em)
		}
	}
}

// csArgumentExpression unwraps the C# argument wrapper used by argument_list.
func csArgumentExpression(node *sitter.Node) *sitter.Node {
	if node != nil && node.Type() == "argument" {
		count := node.NamedChildCount()
		if count > 0 {
			// Named arguments put the label before the value in the named-child list.
			return node.NamedChild(int(count - 1))
		}
	}
	return node
}

func (w *csFlowWalker) handleReturn(node *sitter.Node) {
	if node.Type() != "return_statement" {
		return
	}
	var expr *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() != "semicolon" {
			expr = child
			break
		}
	}
	if expr == nil {
		return
	}
	w.emitCSReturnExpression(expr)
}

// emitCSReturnExpression shares explicit and expression-bodied return semantics.
func (w *csFlowWalker) emitCSReturnExpression(expr *sitter.Node) {
	if csUnderlyingCallExpression(expr) != nil {
		w.recordCSCallResult(expr, w.ownerID, basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row))
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(expr.StartPoint().Column)
	ownerNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	sources := w.flowSources(expr)
	for _, srcID := range sources {
		if srcID == "" {
			continue
		}
		if w.mode == csFlowBase && w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: basetypes.EdgeValueFlow, Meta: csIndexedCandidateMeta(sitter.ContainsNamedType(expr, "element_access_expression"))})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: ownerNode, Kind: basetypes.EdgeValueFlow, Line: line, SourceCol: col, Meta: csIndexedCandidateMeta(sitter.ContainsNamedType(expr, "element_access_expression"))}))
	}
}

func (w *csFlowWalker) handleMemberRead(node *sitter.Node) {
	if !csharpIsReadableMemberAccess(node) {
		return
	}
	fieldID, receiverType := w.resolveFieldAccess(node)
	if fieldID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: fieldID, IsResolved: true}
	meta := map[string]any{basetypes.MetaReceiverType: receiverType}
	if f, ok := w.fieldIndex[receiverType+"::"+extractMemberName(node, w.src)]; ok && f.isStatic {
		meta[basetypes.MetaIsStaticAccess] = true
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeReads, SourceNode: node, Meta: meta})
	w.em.Result.AddEdge(edge)
}

func extractMemberName(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "member_access_expression" {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return strings.TrimSpace(nameNode.Content(src))
}
