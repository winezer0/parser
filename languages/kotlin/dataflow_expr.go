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
		return append([]string(nil), w.scope.bindings[name]...)
	case "function_reference", "callable_reference":
		return w.kotlinFunctionReferenceSources(node)
	case "integer_literal", "long_literal", "real_literal", "character_literal", "string_literal", "boolean_literal", "null_literal":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{
			NodeKind: basetypes.KindConstant, Name: node.Content(w.src), Language: basetypes.LanguageKotlin,
			IsResolved: false,
		}, w.em.Context)}
	case "navigation_expression":
		field, _ := w.resolveKotlinFieldAccess(node)
		if field.id != "" {
			return []string{field.id}
		}
	case "call_expression":
		w.handleKotlinCall(node)
		target := w.kotlinCallTarget(node)
		if target.Name != "" {
			return []string{basetypes.ToNodeIDWithContext(w.kotlinCallSourceToNode(target.Name), w.em.Context)}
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
	if w.mode == ktFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == ktFlowFull && w.isSimpleFlowRoot(node) {
		return nil
	}
	return w.exprSources(node)
}

// emitKotlinAssignment records or emits a direct Kotlin assignment.
func (w *ktFlowWalker) emitKotlinAssignment(source, target string, line int) {
	if w.mode == ktFlowBase {
		if w.facts != nil {
			w.facts.AddAssignment(basetypes.AssignmentFact{Source: source, Target: target, Line: line})
		}
		return
	}
	w.emitKotlinValueFlow(source, target, line)
}

// recordKotlinCallResult records Kotlin's owner-to-local call-result relationship.
func (w *ktFlowWalker) recordKotlinCallResult(node *sitter.Node, target string, line int) {
	if w.mode != ktFlowBase || w.facts == nil || node == nil || target == "" {
		return
	}
	call := ktUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	callee := w.kotlinCallTarget(call)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	calleeID := basetypes.ToNodeIDWithContext(callee, w.em.Context)
	w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: callee, CallLine: line, BaseComplete: true, ResultFacts: []basetypes.CallResultFact{{Source: calleeID, Target: target, Position: 0, Meta: map[string]any{basetypes.MetaCalleeTarget: callee.Name}}}})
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
	case "simple_identifier", "integer_literal", "long_literal", "real_literal", "character_literal", "string_literal", "boolean_literal", "null_literal", "navigation_expression":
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
	receiverType := w.resolveKotlinExprType(receiver)
	if receiverType == "" {
		return ktFieldInfo{}, ""
	}
	field, ok := w.fieldIndex[receiverType+"::"+fieldName]
	if ok {
		return field, receiverType
	}
	return ktFieldInfo{}, ""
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
	node := &basetypes.Node{
		ID:        paramID,
		Kind:      basetypes.KindParam,
		Name:      name,
		FilePath:  w.filePath,
		StartLine: line,
		StartCol:  col,
		EndLine:   line,
		EndCol:    col + len(name),
		Language:  basetypes.LanguageKotlin,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	w.em.Result.AddEdge(w.em.PrepareEdge(w.em.Edge(tsemitter.EdgeSpec{From: paramID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})))
}

// ensureKotlinLocalNode ensures that the local variable node exists, if it does not exist, create it
func (w *ktFlowWalker) ensureKotlinLocalNode(name string, line, col int) string {
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, IsResolved: false}, w.em.Context)
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	node := &basetypes.Node{
		ID:        id,
		Kind:      basetypes.KindLocal,
		Name:      name,
		FilePath:  w.filePath,
		StartLine: line,
		StartCol:  col,
		EndLine:   line,
		EndCol:    col + len(name),
		Language:  basetypes.LanguageKotlin,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	toNode := basetypes.ToNode{ID: w.ownerID, IsResolved: true}
	w.em.Result.AddEdge(w.em.PrepareEdge(w.em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})))
	return id
}

// emitKotlinValueFlow emit data flow edge
func (w *ktFlowWalker) emitKotlinValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	w.em.Result.AddEdge(w.em.PrepareEdge(w.em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeValueFlow, Line: line})))
}

// emitKotlinReturnsToExpr Emits if the expression contains a call to EdgeReturnsTo
func (w *ktFlowWalker) emitKotlinReturnsToExpr(node *sitter.Node, localID string, line int) {
	call := ktUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	w.emitKotlinReturnsTo(call, localID, line)
}

// emitKotlinReturnsTo emits EdgeReturnsTo edge
func (w *ktFlowWalker) emitKotlinReturnsTo(call *sitter.Node, localID string, line int) {
	if call == nil {
		return
	}
	callee := w.kotlinCallTarget(call)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	callTarget := w.kotlinCallSourceToNode(callee.Name)
	toNode := basetypes.ToNode{ID: localID, IsResolved: true}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: basetypes.ToNodeIDWithContext(callTarget, w.em.Context), To: toNode, Kind: basetypes.EdgeReturnsTo, Line: line})
	edge.Meta = map[string]any{basetypes.MetaCalleeTarget: callee.Name}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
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
