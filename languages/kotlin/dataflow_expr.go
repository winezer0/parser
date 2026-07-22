package kotlin

import (
	"github.com/winezer0/parser/basetypes"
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
	w.em.Result.AddEdge(w.em.PrepareEdge(basetypes.MakeEdge(paramID, toNode, basetypes.EdgeMemberOf, w.filePath, line)))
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
	w.em.Result.AddEdge(w.em.PrepareEdge(basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, w.filePath, line)))
	return id
}

// emitKotlinValueFlow emit data flow edge
func (w *ktFlowWalker) emitKotlinValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	w.em.Result.AddEdge(w.em.PrepareEdge(basetypes.MakeEdge(fromID, toNode, basetypes.EdgeValueFlow, w.filePath, line)))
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
	edge := basetypes.MakeEdge(basetypes.ToNodeIDWithContext(callTarget, w.em.Context), toNode, basetypes.EdgeReturnsTo, w.filePath, line)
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

func (w *ktFlowWalker) isCurrentFileKotlinType(name string) bool {
	for _, node := range w.em.Result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == name && node.FilePath == w.filePath {
			return true
		}
	}
	return false
}

// ktUnderlyingCallExpression recursively obtains the underlying call_expression node
func ktUnderlyingCallExpression(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "call_expression" {
		return node
	}
	if node.Type() == "parenthesized_expression" && node.NamedChildCount() > 0 {
		return ktUnderlyingCallExpression(node.NamedChild(0))
	}
	if node.Type() == "if_expression" {
		consequence := node.ChildByFieldName("consequence")
		if c := ktUnderlyingCallExpression(consequence); c != nil {
			return c
		}
		alternative := node.ChildByFieldName("alternative")
		return ktUnderlyingCallExpression(alternative)
	}
	return nil
}

// kotlinCallTarget extracts the call target from call_expression
func (w *ktFlowWalker) kotlinCallTarget(node *sitter.Node) basetypes.ToNode {
	if node == nil || node.Type() != "call_expression" {
		return basetypes.ToNode{}
	}
	fnExpr := node.NamedChild(0)
	if fnExpr == nil {
		return basetypes.ToNode{}
	}
	if fnExpr.Type() == "navigation_expression" {
		name := kotlinNavigationFieldName(fnExpr, w.src)
		if name == "" {
			return basetypes.ToNode{}
		}
		receiver := kotlinNavigationReceiver(fnExpr)
		if receiver != nil {
			recvType := w.resolveKotlinExprType(receiver)
			if recvType != "" {
				return basetypes.ToNode{ID: "[" + recvType + "." + name + "]", Name: name, IsResolved: true}
			}
		}
		return basetypes.ToNode{ID: "[" + name + "]", Name: name, IsResolved: true}
	}
	name := fnExpr.Content(w.src)
	if name == "" {
		return basetypes.ToNode{}
	}
	return basetypes.ToNode{ID: "[" + name + "]", Name: name, IsResolved: true}
}

// kotlinNavigationReceiver gets the receiver node of navigation_expression
func kotlinNavigationReceiver(node *sitter.Node) *sitter.Node {
	if node == nil || node.Type() != "navigation_expression" {
		return nil
	}
	return node.NamedChild(0)
}

// kotlinNavigationFieldName gets the field name of navigation_expression
func kotlinNavigationFieldName(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "navigation_expression" {
		return ""
	}
	for i := 1; i < int(node.NamedChildCount()); i++ {
		suffix := node.NamedChild(i)
		if suffix == nil || suffix.Type() != "navigation_suffix" {
			continue
		}
		for j := 0; j < int(suffix.NamedChildCount()); j++ {
			child := suffix.NamedChild(j)
			if child != nil && child.Type() == "simple_identifier" {
				return child.Content(src)
			}
		}
	}
	return ""
}

// kotlinFindValueArguments finds the value_arguments node from call_expression
// First search through call_suffix, and directly search for value_arguments sub-nodes.
func kotlinFindValueArguments(node *sitter.Node) *sitter.Node {
	if node == nil || node.Type() != "call_expression" {
		return nil
	}
	callSuffix := kotlinFindChild(node, "call_suffix")
	if callSuffix != nil {
		return kotlinFindChild(callSuffix, "value_arguments")
	}
	// Bottom line: value_arguments in some syntax structures may be direct child nodes of call_expression
	return kotlinFindChild(node, "value_arguments")
}

// dedupeStrings string deduplication
func dedupeStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
