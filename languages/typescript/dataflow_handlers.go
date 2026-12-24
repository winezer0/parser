package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type tsFlowBindingState struct {
	binding      []string
	bindingExist bool
	typeName     string
	typeExist    bool
}

func tsFlowLexicalNames(scope *sitter.Node, src []byte) []string {
	if scope == nil || (scope.Type() != "statement_block" && scope.Type() != "for_statement" && scope.Type() != "for_in_statement" && scope.Type() != "for_of_statement") {
		return nil
	}
	names := make(map[string]bool)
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
			collectTSClosureBindingPattern(declarator.ChildByFieldName("name"), src, names)
		}
	}
	result := make([]string, 0, len(names))
	for name := range names {
		result = append(result, name)
	}
	return result
}

func (w *tsFlowWalker) walkLexicalScope(node *sitter.Node, names []string) {
	previous := make(map[string]tsFlowBindingState, len(names))
	for _, name := range names {
		binding, bindingExists := w.scope.bindings[name]
		typeName, typeExists := w.scope.types[name]
		previous[name] = tsFlowBindingState{binding: binding, bindingExist: bindingExists, typeName: typeName, typeExist: typeExists}
		delete(w.scope.bindings, name)
		delete(w.scope.types, name)
	}
	w.walkContents(node)
	for name, state := range previous {
		delete(w.scope.bindings, name)
		delete(w.scope.types, name)
		if state.bindingExist {
			w.scope.bindings[name] = state.binding
		}
		if state.typeExist {
			w.scope.types[name] = state.typeName
		}
	}
}

// tsArrowLexicalReceiver follows lexical this only through arrows to a method.
func tsArrowLexicalReceiver(arrow *sitter.Node, src []byte) string {
	for parent := arrow.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "function_declaration", "function_expression", "generator_function", "generator_function_declaration":
			return ""
		case "method_definition":
			return findEnclosingTSContainer(parent, src)
		case "class_declaration":
			if name := parent.ChildByFieldName("name"); name != nil {
				return name.Content(src)
			}
			return ""
		}
	}
	return ""
}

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
			var sources []string
			if tsUnderlyingCallExpression(valueNode) == nil {
				sources = w.flowSources(valueNode)
			}
			for _, srcID := range sources {
				w.emitTSAssignment(srcID, localID, nameNode)
			}
			if w.mode == tsFlowBase {
				w.recordTSCallResult(valueNode, localID, line)
			}
			if w.mode != tsFlowBase && w.needsCallResultEdge() {
				w.emitReturnsToExpr(valueNode, localID, line)
			}
			w.locationFlow().Bind(localID, valueNode, w.controlDepth > 0)
			w.scope.bindings[name] = []string{localID}
			if ctorType := w.constructorTypeName(valueNode); ctorType != "" {
				w.emitLocalTypedAs(localID, ctorType, line)
			}
			w.recordVariableType(child)
			continue
		}
		w.bindPatternValue(nameNode, valueNode)
	}
}

func (w *tsFlowWalker) constructorTypeName(node *sitter.Node) string {
	return tsConstructorTypeName(node, w.src)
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
	if w.locationFlow().WriteExpression(left, right, w.controlDepth > 0) {
		return
	}
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		if name == "" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		localID := w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		var sources []string
		if tsUnderlyingCallExpression(right) == nil {
			sources = w.flowSources(right)
		}
		for _, srcID := range sources {
			w.emitTSAssignment(srcID, localID, left)
		}
		if w.mode == tsFlowBase {
			w.recordTSCallResult(right, localID, line)
		}
		if w.mode != tsFlowBase && w.needsCallResultEdge() {
			w.emitReturnsToExpr(right, localID, line)
		}
		w.locationFlow().Bind(localID, right, w.controlDepth > 0)
		w.scope.bindings[name] = []string{localID}
		w.recordAssignmentType(left, right)
		return
	}
	if tsIsPatternNode(left) {
		w.bindPatternValue(left, right)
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
			w.emitTSAssignment(srcID, localID, left)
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
	w.refineTSCallReceiver(node)
	functionNode := node.ChildByFieldName("function")
	if functionNode == nil {
		return
	}
	callee := tsCallTarget(functionNode, w.src)
	if functionNode.Type() == operationSyntaxMemberExpression {
		if object := functionNode.ChildByFieldName("object"); object != nil && object.Type() == operationSyntaxCallExpression {
			callee = w.tsCallOccurrenceTarget(node, functionNode)
		}
	}
	if callee.Name == "" && callee.ID == "" {
		return
	}
	calleeText := w.em.ToNodeID(callee)
	line := int(node.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	if w.mode == tsFlowFull && w.facts != nil && w.facts.HasBaseCompleteCallAt(w.ownerID, calleeText, line, col) {
		return
	}
	// semantic classification
	cs := classifyTSCall(functionNode, w.src)
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeText, CalleeNode: callee, CallLine: line, CallCol: col, BaseComplete: true}
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, node)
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
				From: srcID, To: callee, Kind: basetypes.EdgeArgOf, Line: line, SourceCol: col, Meta: meta,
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

func (w *tsFlowWalker) bindPatternValue(patternNode, valueNode *sitter.Node) {
	if patternNode == nil {
		return
	}
	line := int(patternNode.StartPoint().Row) + 1
	var sources []string
	sources = w.flowSources(valueNode)
	returnsTarget := tsUnderlyingCallExpression(valueNode)
	w.bindPatternSources(patternNode, sources, line)
	if returnsTarget != nil && w.needsCallResultEdge() {
		w.emitReturnsToPattern(patternNode, returnsTarget, line)
	}
}

func (w *tsFlowWalker) bindPatternSources(patternNode *sitter.Node, sourceIDs []string, line int) {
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
			w.emitTSAssignment(srcID, localID, patternNode)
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
	toNode, meta, ok := w.fieldAccessTarget(node)
	if !ok {
		return
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeReads, SourceNode: node, Meta: meta})
	w.em.Result.AddEdge(edge)
}

func (w *tsFlowWalker) emitMemberWrite(node *sitter.Node) {
	toNode, meta, ok := w.fieldAccessTarget(node)
	if !ok {
		return
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: toNode, Kind: basetypes.EdgeWrites, SourceNode: node, Meta: meta})
	w.em.Result.AddEdge(edge)
}
