package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *tsFlowWalker) handleVariableDeclaration(node *sitter.Node) {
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
			name := strings.TrimSpace(nameNode.Content(w.src))
			if name == "" {
				continue
			}
			line := int(nameNode.StartPoint().Row) + 1
			localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column))
			for _, srcID := range w.flowSources(valueNode) {
				w.emitTSAssignment(srcID, localID, line)
			}
			if w.mode == tsFlowBase {
				w.recordTSCallResult(valueNode, localID, line)
				w.emitReturnsToExpr(valueNode, localID, line)
			}
			w.scope.bindings[name] = []string{localID}
			if ctorType := w.constructorTypeName(valueNode); ctorType != "" {
				w.emitLocalTypedAs(localID, ctorType, line)
			}
			if typeName := tsVariableTypeName(child, w.src); typeName != "" {
				w.scope.types[name] = typeName
			} else if receiverType := w.resolveExprType(valueNode); receiverType != "" {
				w.scope.types[name] = receiverType
			}
			continue
		}
		w.bindPatternValue(nameNode, valueNode, tsVariableTypeName(child, w.src))
	}
}

func (w *tsFlowWalker) constructorTypeName(node *sitter.Node) string {
	if node == nil || node.Type() != "new_expression" {
		return ""
	}
	constructor := node.ChildByFieldName("constructor")
	if constructor == nil {
		return ""
	}
	return normalizeTypeName(strings.TrimSpace(constructor.Content(w.src)))
}

func (w *tsFlowWalker) emitLocalTypedAs(localID, typeName string, line int) {
	if localID == "" || typeName == "" {
		return
	}
	if !w.hasCurrentFileType(typeName) {
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindType,
		Name:     typeName,
		Language: basetypes.LanguageTypeScript,
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: localID, To: toNode, Kind: basetypes.EdgeTypeCandidate, Line: line, Origin: basetypes.OriginASTInferred, Meta: map[string]any{
		basetypes.MetaTypeEvidence:       string(basetypes.TypeEvidenceInferred),
		basetypes.MetaTypeEvidenceSource: basetypes.TypeEvidenceSourceConstructorDataflow,
	}})
	w.em.Result.AddEdge(edge)
}

func (w *tsFlowWalker) hasCurrentFileType(typeName string) bool {
	for _, node := range w.em.Result.Nodes {
		name := normalizeTypeName(node.Name)
		if node.Kind == basetypes.KindType && name == typeName && node.FilePath == w.filePath {
			return true
		}
	}
	return false
}

func (w *tsFlowWalker) handleAssignment(node *sitter.Node) {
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
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		for _, srcID := range w.flowSources(right) {
			w.emitTSAssignment(srcID, localID, line)
		}
		if w.mode == tsFlowBase {
			w.recordTSCallResult(right, localID, line)
			w.emitReturnsToExpr(right, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		if receiverType := w.resolveExprType(right); receiverType != "" {
			w.scope.types[name] = receiverType
		}
		return
	}
	if tsIsPatternNode(left) {
		w.bindPatternValue(left, right, "")
		return
	}
	if tsIsMemberLikeAccess(left) {
		w.handleMemberWrite(left)
	}
}

func (w *tsFlowWalker) handleAugmentedAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	line := int(left.StartPoint().Row) + 1
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		for _, srcID := range append(w.flowSources(left), w.flowSources(right)...) {
			w.emitTSAssignment(srcID, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
	if tsIsMemberLikeAccess(left) {
		w.emitMemberRead(left)
		w.emitMemberWrite(left)
		return
	}
}

func (w *tsFlowWalker) handleCall(node *sitter.Node) {
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := tsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	calleeText := w.em.ToNodeID(callee)
	line := int(node.StartPoint().Row) + 1
	if w.mode == tsFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeText, line) {
		return
	}
	// semantic classification
	cs := classifyTSCall(functionNode, w.src)
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeText, CalleeNode: callee, CallLine: line, BaseComplete: true}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		for _, srcID := range w.flowSources(arg) {
			meta := map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
			}
			if w.mode == tsFlowBase {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: meta})
				continue
			}
			edge := w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: callee, Kind: basetypes.EdgeArgOf, Line: line, Meta: meta,
			})
			w.em.Result.AddEdge(edge)
		}
		if w.mode == tsFlowBase && len(w.flowSources(arg)) == 0 && !isTSBaseSource(arg) {
			fact.BaseComplete = false
		}
	}
	if w.mode == tsFlowBase && w.facts != nil {
		w.facts.AddCall(fact)
	}
}

func (w *tsFlowWalker) handleMemberRead(node *sitter.Node) {
	if !tsIsReadableMemberAccess(node) {
		return
	}
	w.emitMemberRead(node)
}

func (w *tsFlowWalker) bindPatternValue(patternNode, valueNode *sitter.Node, declaredType string) {
	if patternNode == nil {
		return
	}
	line := int(patternNode.StartPoint().Row) + 1
	var sources []string
	sources = w.flowSources(valueNode)
	returnsTarget := tsUnderlyingCallExpression(valueNode)
	w.bindPatternSources(patternNode, sources, declaredType, line)
	if returnsTarget != nil && w.mode == tsFlowBase {
		w.emitReturnsToPattern(patternNode, returnsTarget, line)
	}
}

func (w *tsFlowWalker) bindPatternSources(patternNode *sitter.Node, sourceIDs []string, declaredType string, line int) {
	if patternNode == nil {
		return
	}
	switch patternNode.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := strings.TrimSpace(patternNode.Content(w.src))
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(patternNode.StartPoint().Column))
		for _, srcID := range sourceIDs {
			w.emitTSAssignment(srcID, localID, line)
		}
		w.scope.bindings[name] = []string{localID}
		if declaredType != "" {
			w.scope.types[name] = declaredType
		}
	case "array_pattern", "object_pattern":
		for i := 0; i < int(patternNode.NamedChildCount()); i++ {
			w.bindPatternSources(patternNode.NamedChild(i), sourceIDs, declaredType, line)
		}
	case "pair_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("value"), sourceIDs, declaredType, line)
	case "object_assignment_pattern", "assignment_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("left"), sourceIDs, declaredType, line)
	}
}

func (w *tsFlowWalker) emitReturnsToPattern(patternNode, callNode *sitter.Node, line int) {
	if patternNode == nil || callNode == nil {
		return
	}
	switch patternNode.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := strings.TrimSpace(patternNode.Content(w.src))
		if name == "" {
			return
		}
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(patternNode.StartPoint().Column))
		w.scope.bindings[name] = []string{localID}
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

func (w *tsFlowWalker) handleMemberWrite(node *sitter.Node) {
	if !tsIsWritableMemberAccess(node) {
		return
	}
	w.emitMemberWrite(node)
}

func (w *tsFlowWalker) handleUpdateExpression(node *sitter.Node) {
	if node == nil || node.Type() != "update_expression" {
		return
	}
	argument := node.ChildByFieldName("argument")
	if !tsIsMemberLikeAccess(argument) {
		return
	}
	w.emitMemberRead(argument)
	w.emitMemberWrite(argument)
}

func (w *tsFlowWalker) emitMemberRead(node *sitter.Node) {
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

// handleReturnStatement processes return statements as intra-function value flow.
// Direction: From=return value source -> To=function(owner).
func (w *tsFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil && node.NamedChildCount() > 0 {
		expr = node.NamedChild(0)
	}
	if expr == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	if calls := tsReturnCallExpressions(expr); len(calls) > 0 {
		for _, call := range calls {
			for _, srcID := range w.returnSources(call) {
				if srcID == "" {
					continue
				}
				if w.mode == tsFlowBase {
					if w.facts != nil {
						w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: basetypes.EdgeReturnsTo})
					}
					continue
				}
				w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line}))
			}
		}
		return
	}
	for _, srcID := range w.returnSources(expr) {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		if w.mode == tsFlowBase {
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
func (w *tsFlowWalker) returnSources(node *sitter.Node) []string {
	call := tsUnderlyingCallExpression(node)
	if call == nil {
		return w.flowSources(node)
	}
	functionNode := call.ChildByFieldName("function")
	if functionNode == nil {
		return w.flowSources(node)
	}
	callee := tsCallTarget(functionNode, w.src)
	if callee.Name == "" && callee.ID == "" {
		return w.flowSources(node)
	}
	return []string{

		w.em.ToNodeID(basetypes.ToNode{
			NodeKind: basetypes.KindFunction, Name: callee.Name, IsResolved: false,
		}),
	}
}

func (w *tsFlowWalker) emitMemberWrite(node *sitter.Node) {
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
