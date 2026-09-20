package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *jsFlowWalker) handleVariableDeclaration(node *sitter.Node) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != "variable_declarator" {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		valueNode := child.ChildByFieldName("value")
		if nameNode.Type() == "identifier" {
			name := nameNode.Content(w.src)
			if name == "" {
				continue
			}
			line := int(nameNode.StartPoint().Row) + 1
			localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column))
			for _, srcID := range w.flowSources(valueNode) {
				w.emitJSAssignment(srcID, localID, line)
			}
			if w.mode == jsFlowBase {
				w.recordJSCallResult(valueNode, localID, line)
			}
			w.scope.bindings[name] = []string{localID}
			if typeName := w.constructorTypeName(valueNode); typeName != "" {
				w.scope.types[name] = typeName
				w.emitLocalTypedAs(localID, typeName, line)
			}
			continue
		}
		w.bindPatternValue(nameNode, valueNode)
	}
}

func (w *jsFlowWalker) constructorTypeName(node *sitter.Node) string {
	if node == nil || node.Type() != "new_expression" {
		return ""
	}
	constructor := node.ChildByFieldName("constructor")
	if constructor == nil {
		return ""
	}
	return strings.TrimSpace(constructor.Content(w.src))
}

func (w *jsFlowWalker) emitLocalTypedAs(localID, typeName string, line int) {
	if localID == "" || typeName == "" {
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindType,
		Name:     typeName,
		Language: basetypes.LanguageJavaScript,
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: localID, To: toNode, Kind: basetypes.EdgeTypeCandidate, Line: line, Origin: basetypes.OriginASTInferred, Meta: map[string]any{
		basetypes.MetaTypeEvidence:       string(basetypes.TypeEvidenceInferred),
		basetypes.MetaTypeEvidenceSource: basetypes.TypeEvidenceSourceConstructorDataflow,
	}})
	w.em.Result.AddEdge(edge)
}

func (w *jsFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if left.Type() == "identifier" {
		name := left.Content(w.src)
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
		for _, srcID := range w.flowSources(right) {
			w.emitJSAssignment(srcID, localID, line)
		}
		if w.mode == jsFlowBase {
			w.recordJSCallResult(right, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
	if jsIsPatternNode(left) {
		w.bindPatternValue(left, right)
		return
	}
	if jsIsMemberLikeAccess(left) {
		w.handleMemberWrite(left)
	}
}

func (w *jsFlowWalker) handleAugmentedAssignment(node *sitter.Node) {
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
		var localID string
		if ids, ok := w.scope.bindings[name]; ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		for _, srcID := range append(w.flowSources(left), w.flowSources(right)...) {
			w.emitJSAssignment(srcID, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
	if jsIsMemberLikeAccess(left) {
		w.emitMemberRead(left)
		w.emitMemberWrite(left)
	}
}

func (w *jsFlowWalker) handleCall(node *sitter.Node) {
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := jsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	calleeText := w.em.ToNodeID(callee)
	semantic := classifyJSRequestCall(functionNode, w.src)
	line := int(node.StartPoint().Row) + 1
	if w.mode == jsFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeText, line) {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	baseComplete := true
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeText, CalleeNode: callee, CallLine: line, CallCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), BaseComplete: true,
		Semantic: basetypes.FlowSemanticFact{Category: semantic.category, Helper: semantic.helper}}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		for _, srcID := range w.flowSources(arg) {
			meta := map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i), basetypes.MetaCallerCallable: w.ownerID}
			if semantic.category != "" {
				meta[basetypes.MetaSemanticCategory] = semantic.category
				meta[basetypes.MetaHelper] = semantic.helper
			}
			if w.mode == jsFlowBase {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: meta})
				continue
			}
			edge := w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: callee, Kind: basetypes.EdgeArgOf, Line: line, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
				Meta: meta,
			})
			w.em.Result.AddEdge(edge)
		}
		if w.mode == jsFlowBase && len(w.flowSources(arg)) == 0 && !isJSBaseSource(arg) {
			baseComplete = false
		}
	}
	if w.mode == jsFlowBase && w.facts != nil {
		fact.BaseComplete = baseComplete
		w.facts.AddCall(fact)
	}
}

func (w *jsFlowWalker) handleMemberRead(node *sitter.Node) {
	if !jsIsReadableMemberAccess(node) {
		return
	}
	w.emitMemberRead(node)
}

func (w *jsFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil && node.NamedChildCount() > 0 {
		expr = node.NamedChild(0)
	}
	if expr == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	if calls := jsReturnCallExpressions(expr); len(calls) > 0 {
		for _, call := range calls {
			for _, srcID := range w.returnSources(call) {
				if srcID == "" {
					continue
				}
				if w.mode == jsFlowBase {
					if w.facts != nil {
						w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: basetypes.EdgeReturnsTo})
					}
					continue
				}
				w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line, Meta: map[string]any{basetypes.MetaCallerCallable: w.ownerID}}))
			}
		}
		return
	}
	for _, srcID := range w.returnSources(expr) {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		if w.mode == jsFlowBase {
			if w.facts != nil {
				w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: kind})
			}
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: basetypes.ToNodeFromID(w.ownerID), Kind: kind,
			SourceFile: w.filePath, Line: line,
		}))
	}
}

// returnSources preserves the callable target for return call().field and similar expressions.
func (w *jsFlowWalker) returnSources(node *sitter.Node) []string {
	call := jsUnderlyingCallExpression(node)
	if call == nil {
		return w.flowSources(node)
	}
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return w.flowSources(node)
	}
	callee := jsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return w.flowSources(node)
	}
	return []string{

		w.em.ToNodeID(basetypes.ToNode{
			NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false,
		}),
	}
}

func (w *jsFlowWalker) bindPatternValue(patternNode, valueNode *sitter.Node) {
	if patternNode == nil {
		return
	}
	line := int(patternNode.StartPoint().Row) + 1
	var sources []string
	sources = w.flowSources(valueNode)
	returnsTarget := jsUnderlyingCallExpression(valueNode)
	w.bindPatternSources(patternNode, sources, line)
	if returnsTarget != nil && w.mode == jsFlowBase {
		w.emitReturnsToPattern(patternNode, returnsTarget, line)
	}
}

func (w *jsFlowWalker) bindPatternSources(patternNode *sitter.Node, sourceIDs []string, line int) {
	if patternNode == nil {
		return
	}
	switch patternNode.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := patternNode.Content(w.src)
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(patternNode.StartPoint().Column))
		for _, srcID := range sourceIDs {
			w.emitJSAssignment(srcID, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
	case "array_pattern", "object_pattern":
		for i := 0; i < int(patternNode.NamedChildCount()); i++ {
			w.bindPatternSources(patternNode.NamedChild(i), sourceIDs, line)
		}
	case "pair_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("value"), sourceIDs, line)
	case "object_assignment_pattern", "assignment_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("left"), sourceIDs, line)
	}
}

func (w *jsFlowWalker) emitReturnsToPattern(patternNode, callNode *sitter.Node, line int) {
	if patternNode == nil || callNode == nil {
		return
	}
	switch patternNode.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := patternNode.Content(w.src)
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(patternNode.StartPoint().Column))
		w.scope.bindings[name] = []string{localID}
		w.recordJSCallResult(callNode, localID, line)
		w.emitReturnsTo(callNode, localID, line)
	case "array_pattern", "object_pattern":
		for i := 0; i < int(patternNode.NamedChildCount()); i++ {
			w.emitReturnsToPattern(patternNode.NamedChild(i), callNode, line)
		}
	case "pair_pattern":
		w.emitReturnsToPattern(patternNode.ChildByFieldName("value"), callNode, line)
	case "object_assignment_pattern", "assignment_pattern":
		w.emitReturnsToPattern(patternNode.ChildByFieldName("left"), callNode, line)
	}
}

func (w *jsFlowWalker) handleMemberWrite(node *sitter.Node) {
	if !jsIsWritableMemberAccess(node) {
		return
	}
	w.emitMemberWrite(node)
}

func (w *jsFlowWalker) handleUpdateExpression(node *sitter.Node) {
	if node == nil || node.Type() != "update_expression" {
		return
	}
	argument := node.ChildByFieldName("argument")
	if !jsIsMemberLikeAccess(argument) {
		return
	}
	w.emitMemberRead(argument)
	w.emitMemberWrite(argument)
}

func (w *jsFlowWalker) emitMemberRead(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	meta := map[string]any{basetypes.MetaReceiverType: receiverType}
	if field.isStatic {
		meta[basetypes.MetaIsStaticAccess] = true
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeReads, Line: line, Meta: meta})
	w.em.Result.AddEdge(edge)
}

func (w *jsFlowWalker) emitMemberWrite(node *sitter.Node) {
	field, receiverType := w.resolveFieldAccess(node)
	if field.id == "" || receiverType == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
	meta := map[string]any{basetypes.MetaReceiverType: receiverType}
	if field.isStatic {
		meta[basetypes.MetaIsStaticAccess] = true
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeWrites, Line: line, Meta: meta})
	w.em.Result.AddEdge(edge)
}
