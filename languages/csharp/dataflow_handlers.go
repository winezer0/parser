package csharp

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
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
			w.scope.bindings[name] = nil
			if typeNode := decl.ChildByFieldName("type"); typeNode != nil {
				w.scope.types[name] = normalizeCSharpTypeName(typeNode.Content(w.src))
			}
			continue
		}
		line := int(nameNode.StartPoint().Row) + 1
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column))
		sources := w.flowSources(valueNode)
		for _, srcID := range sources {
			w.emitCSAssignment(srcID, localID, line)
		}
		if w.mode == csFlowBase {
			w.recordCSCallResult(valueNode, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		if typeNode := decl.ChildByFieldName("type"); typeNode != nil {
			w.scope.types[name] = normalizeCSharpTypeName(typeNode.Content(w.src))
		} else if receiverType := w.resolveExprType(valueNode); receiverType != "" {
			w.scope.types[name] = receiverType
		}
	}
}

func (w *csFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		if name == "" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		sources := w.flowSources(right)
		for _, srcID := range sources {
			w.emitCSAssignment(srcID, localID, line)
		}
		if w.mode == csFlowBase {
			w.recordCSCallResult(right, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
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
				w.emitValueFlow(srcID, fieldID, line)
			}
		}
	}
}

func (w *csFlowWalker) handleCall(node *sitter.Node) {
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := csCallTarget(node, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	// semantic classification
	cs := classifyCSharpCall(functionNode, w.src)
	var calleeToNode basetypes.ToNode
	if callee.ID != "" {
		calleeToNode = basetypes.ToNode{ID: callee.ID, IsResolved: true}
	} else {
		calleeToNode = basetypes.ToNode{ID: w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false}), IsResolved: true}
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child != nil && child.Type() == "argument_list" {
				args = child
				break
			}
		}
	}
	if args == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	calleeID := calleeToNode.ID
	if calleeID == "" {
		calleeID = w.em.ToNodeID(calleeToNode)
	}
	if w.mode == csFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeID, line) {
		return
	}
	if w.mode == csFlowBase && w.facts != nil {
		fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeToNode, CallLine: line, BaseComplete: true, Semantic: basetypes.FlowSemanticFact{Category: cs.category, Helper: cs.helper}}
		for i := 0; i < int(args.NamedChildCount()); i++ {
			for _, srcID := range w.flowSources(csArgumentExpression(args.NamedChild(i))) {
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
		for _, srcID := range sources {
			meta := map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
			}
			edge := w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: calleeToNode, Kind: basetypes.EdgeArgOf, Line: line, Meta: meta})
			w.em.Result.AddEdge(edge)
		}
	}
}

// csArgumentExpression unwraps the C# argument wrapper used by argument_list.
func csArgumentExpression(node *sitter.Node) *sitter.Node {
	if node != nil && node.Type() == "argument" && node.NamedChildCount() > 0 {
		return node.NamedChild(0)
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
	line := int(node.StartPoint().Row) + 1
	ownerNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	sources := w.flowSources(expr)
	if w.mode == csFlowBase && len(sources) == 0 && expr.Type() == "invocation_expression" {
		callee := csCallTarget(expr, w.src)
		if callee.ID != "" {
			sources = []string{callee.ID}
		} else if callee.Name != "" {
			sources = []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false})}
		}
	}
	for _, srcID := range sources {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		if expr.Type() == "invocation_expression" {
			kind = basetypes.EdgeReturnsTo
		}
		if w.mode == csFlowBase && w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: kind})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: ownerNode, Kind: kind, Line: line}))
	}
}

func (w *csFlowWalker) handleMemberRead(node *sitter.Node) {
	if !csIsReadableContext(node, w.src) {
		return
	}
	fieldID, receiverType := w.resolveFieldAccess(node)
	if fieldID == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: fieldID, IsResolved: true}
	meta := map[string]any{basetypes.MetaReceiverType: receiverType}
	if f, ok := w.fieldIndex[receiverType+"::"+extractMemberName(node, w.src)]; ok && f.isStatic {
		meta[basetypes.MetaIsStaticAccess] = true
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeReads, Line: line, Meta: meta})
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

func csIsReadableContext(node *sitter.Node, src []byte) bool {
	if node == nil || node.Type() != "member_access_expression" {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return true
	}
	if parent.Type() == "invocation_expression" {
		if fn := parent.ChildByFieldName("function"); fn != nil && fn.Equal(node) {
			return false
		}
	}
	if parent.Type() == "assignment_expression" {
		if left := parent.ChildByFieldName("left"); left != nil && left.Equal(node) {
			return false
		}
	}
	if parent.Type() == "postfix_unary_expression" || parent.Type() == "prefix_unary_expression" {
		text := strings.TrimSpace(parent.Content(src))
		if strings.HasPrefix(text, "++") || strings.HasPrefix(text, "--") || strings.HasSuffix(text, "++") || strings.HasSuffix(text, "--") {
			return false
		}
	}
	return true
}
