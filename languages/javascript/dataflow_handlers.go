package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type jsFlowBindingState struct {
	binding []string
	exists  bool
}

func jsFlowLexicalNames(scope *sitter.Node, src []byte) []string {
	if scope == nil || (scope.Type() != "statement_block" && scope.Type() != "for_statement" && scope.Type() != "for_in_statement") {
		return nil
	}
	names := make(map[string]struct{})
	for i := 0; i < int(scope.NamedChildCount()); i++ {
		declaration := scope.NamedChild(i)
		if declaration == nil || declaration.Type() != "lexical_declaration" {
			continue
		}
		for j := 0; j < int(declaration.NamedChildCount()); j++ {
			declarator := declaration.NamedChild(j)
			if declarator == nil || declarator.Type() != "variable_declarator" {
				continue
			}
			for _, identifier := range jsBindingIdentifiers(declarator.ChildByFieldName("name")) {
				if name := strings.TrimSpace(identifier.Content(src)); name != "" {
					names[name] = struct{}{}
				}
			}
		}
	}
	result := make([]string, 0, len(names))
	for name := range names {
		result = append(result, name)
	}
	return result
}

func (w *jsFlowWalker) walkLexicalScope(node *sitter.Node, names []string) {
	previous := make(map[string]jsFlowBindingState, len(names))
	for _, name := range names {
		binding, exists := w.scope.bindings[name]
		previous[name] = jsFlowBindingState{binding: binding, exists: exists}
		delete(w.scope.bindings, name)
	}
	w.walkContents(node)
	for name, state := range previous {
		delete(w.scope.bindings, name)
		if state.exists {
			w.scope.bindings[name] = state.binding
		}
	}
}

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
			var sources []string
			if jsUnderlyingCallExpression(valueNode) == nil {
				sources = w.flowSources(valueNode)
			}
			for _, srcID := range sources {
				w.emitJSAssignment(srcID, localID, nameNode)
			}
			w.recordJSCallResult(valueNode, localID, line)
			w.locationFlow().Bind(localID, valueNode, w.controlDepth > 0)
			w.scope.bindings[name] = []string{localID}
			if typeName := jsConstructorName(valueNode, w.src); typeName != "" {
				w.emitLocalTypedAs(localID, typeName, line)
			}
			continue
		}
		w.bindPatternValue(nameNode, valueNode)
	}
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
	if w.locationFlow().WriteExpression(left, right, w.controlDepth > 0) {
		return
	}
	if left.Type() == "identifier" {
		name := left.Content(w.src)
		if name == "" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[name]; w.controlDepth > 0 && ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		var sources []string
		if jsUnderlyingCallExpression(right) == nil {
			sources = w.flowSources(right)
		}
		for _, srcID := range sources {
			w.emitJSAssignment(srcID, localID, left)
		}
		w.recordJSCallResult(right, localID, line)
		w.locationFlow().Bind(localID, right, w.controlDepth > 0)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if jsIsPatternNode(left) {
		w.bindPatternValue(left, right)
		return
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
			w.emitJSAssignment(srcID, localID, left)
		}
		w.scope.bindings[name] = []string{localID}
		return
	}
}

func (w *jsFlowWalker) handleCall(node *sitter.Node) {
	w.refineJSCallReceiver(node)
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := jsCallTarget(functionNode, w.src)
	if functionNode.Type() == operationSyntaxMemberExpression {
		if object := functionNode.ChildByFieldName("object"); object != nil && object.Type() == operationSyntaxCallExpression {
			callee = w.jsCallOccurrenceTarget(node, functionNode)
		}
	}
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
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, node)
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

func (w *jsFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil && node.NamedChildCount() > 0 {
		expr = node.NamedChild(0)
	}
	if expr == nil {
		return
	}
	w.handleReturnExpression(expr)
}

// handleReturnExpression shares explicit and expression-bodied arrow return facts.
func (w *jsFlowWalker) handleReturnExpression(expr *sitter.Node) {
	if expr == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(expr.StartPoint().Column)
	if calls := jsReturnCallExpressions(expr); len(calls) > 0 {
		for _, call := range calls {
			w.recordJSCallResult(call, w.ownerID, line)
		}
		return
	}
	for _, srcID := range w.returnSources(expr) {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		if w.mode == jsFlowFull && w.baseReturnCovered(srcID, line, col, kind) {
			continue
		}
		if w.mode == jsFlowBase {
			if w.facts != nil {
				w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: kind})
			}
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: basetypes.ToNodeFromID(w.ownerID), Kind: kind,
			SourceFile: w.filePath, Line: line, SourceCol: col,
		}))
	}
}

// baseReturnCovered reports an exact return fact already emitted by BaseValueFlow.
func (w *jsFlowWalker) baseReturnCovered(source string, line, col int, kind basetypes.EdgeKind) bool {
	if w.facts == nil || !w.facts.Collected {
		return false
	}
	for _, fact := range w.facts.Returns {
		if fact.Source == source && fact.Target == w.ownerID && fact.Line == line && fact.SourceCol == col && fact.Kind == kind {
			return true
		}
	}
	return false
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
	if returnsTarget != nil {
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
			w.emitJSAssignment(srcID, localID, patternNode)
		}
		w.scope.bindings[name] = []string{localID}
	case "array_pattern", "object_pattern":
		for i := 0; i < int(patternNode.NamedChildCount()); i++ {
			w.bindPatternSources(patternNode.NamedChild(i), sourceIDs, line)
		}
	case "pair_pattern":
		w.bindPatternSources(patternNode.ChildByFieldName("value"), sourceIDs, line)
	case "rest_pattern":
		if patternNode.NamedChildCount() > 0 {
			w.bindPatternSources(patternNode.NamedChild(0), sourceIDs, line)
		}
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
	case "array_pattern", "object_pattern":
		for i := 0; i < int(patternNode.NamedChildCount()); i++ {
			w.emitReturnsToPattern(patternNode.NamedChild(i), callNode, line)
		}
	case "pair_pattern":
		w.emitReturnsToPattern(patternNode.ChildByFieldName("value"), callNode, line)
	case "rest_pattern":
		if patternNode.NamedChildCount() > 0 {
			w.emitReturnsToPattern(patternNode.NamedChild(0), callNode, line)
		}
	case "object_assignment_pattern", "assignment_pattern":
		w.emitReturnsToPattern(patternNode.ChildByFieldName("left"), callNode, line)
	}
}
