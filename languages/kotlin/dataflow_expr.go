package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// exprSources returns a list of source node IDs for expressions
func (w *ktFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "simple_identifier":
		name := node.Content(w.src)
		if w.ownerReceiver != "" {
			if field, ok := w.fieldIndex[w.ownerReceiver+"::"+name]; ok && !kotlinLocalShadowsField(node, name, w.em.Result.LexicalIndex) {
				return []string{field.id}
			}
		}
		return append(append([]string(nil), w.scope.bindings[name]...), w.kotlinOpaqueContentReads(node)...)
	case "function_reference", "callable_reference":
		return w.kotlinFunctionReferenceSources(node)
	case "integer_literal", "long_literal", "real_literal", "character_literal", "string_literal", "boolean_literal", "null_literal":
		return []string{

			w.em.ToNodeID(basetypes.ToNode{
				NodeKind: basetypes.KindConstant, Name: node.Content(w.src), Language: basetypes.LanguageKotlin,
				IsResolved: false,
			}),
		}
	case "navigation_expression":
		if access, ok := w.memberLocation(node); ok {
			return []string{w.locationValues().Read(access)}
		}
		field, _ := w.resolveKotlinFieldAccess(node)
		if field.id != "" {
			return []string{field.id}
		}
	case operationSyntaxIndexingExpression:
		if access, ok := w.indexedLocation(node); ok {
			return append([]string{w.locationValues().Read(access)}, w.kotlinOpaqueContentReads(node.NamedChild(0))...)
		}
	case "call_expression":
		w.handleKotlinCall(node)
		target := w.kotlinCallTarget(node)
		if target.NodeKind == basetypes.KindType {
			return []string{w.em.ToNodeID(target)}
		}
		if target.Name != "" {
			return []string{w.em.ToNodeID(w.kotlinCallSourceToNode(target.Name))}
		}
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "additive_expression", "multiplicative_expression", "range_expression",
		"comparison_expression", "equality_expression", "conjunction_expression",
		"disjunction_expression", "infix_expression", "elvis_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	case "if_expression":
		var sources []string
		consequence := node.ChildByFieldName("consequence")
		alternative := node.ChildByFieldName("alternative")
		sources = append(sources, w.exprSources(consequence)...)
		sources = append(sources, w.exprSources(alternative)...)
		return dedupeStrings(sources)
	case "when_expression":
		return w.kotlinWhenSources(node)
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupeStrings(sources)
}

// simpleExprSources returns bounded Kotlin sources supported by BaseValueFlow.
func (w *ktFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "simple_identifier":
		return w.exprSources(node)
	case "function_reference", "callable_reference":
		return w.kotlinFunctionReferenceSources(node)
	case "integer_literal", "long_literal", "real_literal", "character_literal", "string_literal", "boolean_literal", "null_literal":
		return w.exprSources(node)
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	case "call_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child != nil && child.Type() != "navigation_expression" && child.Type() != "simple_identifier" {
				sources = append(sources, w.simpleExprSources(child)...)
			}
		}
		return dedupeStrings(sources)
	case "call_suffix", "value_arguments", "value_argument", "annotated_lambda", "lambda_literal", "function_literal", "control_structure_body", "statements":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.simpleExprSources(node.NamedChild(i))...)
		}
		return dedupeStrings(sources)
	}
	return nil
}

// flowSources returns sources owned by the active value-flow stage.
func (w *ktFlowWalker) flowSources(node *sitter.Node) []string {
	if node != nil && (node.Type() == kotlinLambdaLiteral || node.Type() == kotlinAnonymousFunction) {
		return nil
	}
	if w.mode == ktFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == ktFlowFull && w.facts != nil && w.facts.Collected && w.isSimpleFlowRoot(node) {
		return w.kotlinOpaqueContentReads(node)
	}
	return w.exprSources(node)
}

// emitKotlinAssignment records or emits a direct Kotlin assignment.
func (w *ktFlowWalker) emitKotlinAssignment(source, target string, node *sitter.Node) {
	if node == nil || source == "" || target == "" {
		return
	}
	fact := basetypes.AssignmentFact{Source: source, Target: target,
		Line:      basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row),
		SourceCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		Meta:      map[string]any{basetypes.MetaCallerCallable: w.ownerID}}
	if w.mode == ktFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(fact)
		}
		return
	}
	materializeKotlinAssignmentFact(fact, w.em)
}

// recordKotlinCallResult records Kotlin's owner-to-local call-result relationship.
func (w *ktFlowWalker) recordKotlinCallResult(node *sitter.Node, target string, line int) {
	if node == nil || target == "" {
		return
	}
	call := ktUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	w.refineKotlinCallReceiver(call)
	callee := w.kotlinCallTarget(call)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	calleeID := w.em.ToNodeID(callee)
	line = basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: callee, CallLine: line, CallCol: col, BaseComplete: true,
		ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0,
			Meta: map[string]any{basetypes.MetaCalleeTarget: calleeID, basetypes.MetaReturnsToCall: true}}}}
	if w.mode == ktFlowBase {
		if w.facts != nil {
			w.facts.AddCall(fact)
		}
		return
	}
	if w.facts == nil || !w.facts.Collected {
		materializeKotlinCallFact(fact, w.em)
	}
}

// isKotlinBaseSource reports whether an expression is supported by BaseValueFlow.
func isKotlinBaseSource(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "simple_identifier", "integer_literal", "long_literal", "real_literal", "character_literal", "string_literal", "boolean_literal", "null_literal":
		return true
	case "parenthesized_expression":
		return node.NamedChildCount() > 0 && isKotlinBaseSource(node.NamedChild(0))
	default:
		return false
	}
}

// isSimpleFlowRoot reports roots whose direct propagation is owned by BaseValueFlow.
func (w *ktFlowWalker) isSimpleFlowRoot(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "simple_identifier", "integer_literal", "long_literal", "real_literal", "character_literal", "string_literal", "boolean_literal", "null_literal":
		return true
	case "parenthesized_expression":
		if node.NamedChildCount() == 0 {
			return false
		}
		return w.isSimpleFlowRoot(node.NamedChild(0))
	default:
		return false
	}
}

// kotlinWhenSources handles the branch sources of when_expression
func (w *ktFlowWalker) kotlinWhenSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != "when_entry" {
			continue
		}
		body := kotlinFindChild(child, "control_structure_body")
		sources = append(sources, w.exprSources(body)...)
	}
	return dedupeStrings(sources)
}

// resolveKotlinFieldAccess resolves the field information and receiver type of the field access expression
func (w *ktFlowWalker) resolveKotlinFieldAccess(node *sitter.Node) (ktFieldInfo, string) {
	if node == nil || node.Type() != "navigation_expression" {
		return ktFieldInfo{}, ""
	}
	receiver := kotlinNavigationReceiver(node)
	fieldName := kotlinNavigationFieldName(node, w.src)
	if receiver == nil || fieldName == "" {
		return ktFieldInfo{}, ""
	}
	receiverType := ""
	if name := kotlinSimpleReceiverName(receiver, w.src); name != "" {
		receiverType = kotlinReceiverTypeForCall(node, name, nil, w.src, w.em.Result.LexicalIndex)
	} else {
		receiverType = w.resolveKotlinExprType(receiver)
	}
	if receiverType == "" {
		return ktFieldInfo{}, ""
	}
	field, ok := w.fieldIndex[receiverType+"::"+fieldName]
	if ok {
		return field, receiverType
	}
	return ktFieldInfo{}, receiverType
}

// resolveKotlinExprType resolves the type of expression node
func (w *ktFlowWalker) resolveKotlinExprType(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "simple_identifier":
		name := node.Content(w.src)
		if name == "" {
			return ""
		}
		if typeName := w.scope.types[name]; typeName != "" {
			return typeName
		}
		return name
	case "navigation_expression":
		field, _ := w.resolveKotlinFieldAccess(node)
		if field.fieldType != "" {
			return field.fieldType
		}
		if field.id != "" {
			for _, n := range w.em.Result.Nodes {
				if n.ID == field.id {
					if ft, ok := n.Meta[basetypes.MetaFieldType].(string); ok {
						return ft
					}
				}
			}
		}
		return ""
	case "call_expression":
		target := w.kotlinCallTarget(node)
		return target.Name
	case "this_expression":
		return w.ownerReceiver
	default:
		return ""
	}
}

// ensureKotlinParamNode ensures that the parameter node exists, if it does not exist, create it
func (w *ktFlowWalker) ensureKotlinParamNode(paramID, name string, line, col int) {
	for _, node := range w.em.Result.Nodes {
		if node.ID == paramID {
			return
		}
	}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: paramID, Kind: basetypes.KindParam, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name), Language: basetypes.LanguageKotlin,
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: paramID, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: basetypes.EdgeParamOf, Line: line}))
}

// ensureKotlinLocalNode ensures that the local variable node exists, if it does not exist, create it
func (w *ktFlowWalker) ensureKotlinLocalNode(name string, line, col int) string {
	id := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: w.filePath, IsResolved: false})
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindLocal, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name), Language: basetypes.LanguageKotlin,
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: id, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: basetypes.EdgeMemberOf, Line: line}))
	return id
}

func (w *ktFlowWalker) kotlinCallSourceToNode(name string) basetypes.ToNode {
	kind := basetypes.KindFunction
	if w.isCurrentFileKotlinType(name) {
		kind = basetypes.KindType
	}
	return basetypes.ToNode{
		NodeKind: kind,
		Name:     name,
		Language: basetypes.LanguageKotlin,
	}
}
