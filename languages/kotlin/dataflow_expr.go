package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// exprSources 返回表达式的来源节点 ID 列表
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

// kotlinWhenSources 处理 when_expression 的分支来源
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

// resolveKotlinFieldAccess 解析字段访问表达式的字段信息和 receiver 类型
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

// resolveKotlinExprType 解析表达式节点的类型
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

// ensureKotlinParamNode 确保参数节点已存在，若不存在则创建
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

// ensureKotlinLocalNode 确保本地变量节点存在，若不存在则创建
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

// emitKotlinValueFlow 发射数据流边
func (w *ktFlowWalker) emitKotlinValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	toNode := basetypes.ToNode{ID: toID, IsResolved: true}
	w.em.Result.AddEdge(w.em.PrepareEdge(basetypes.MakeEdge(fromID, toNode, basetypes.EdgeValueFlow, w.filePath, line)))
}

// emitKotlinReturnsToExpr 若表达式包含调用则发射 EdgeReturnsTo
func (w *ktFlowWalker) emitKotlinReturnsToExpr(node *sitter.Node, localID string, line int) {
	call := ktUnderlyingCallExpression(node)
	if call == nil {
		return
	}
	w.emitKotlinReturnsTo(call, localID, line)
}

// emitKotlinReturnsTo 发射 EdgeReturnsTo 边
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

// ktUnderlyingCallExpression 递归获取底层的 call_expression 节点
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

// kotlinCallTarget 从 call_expression 提取调用目标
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

// kotlinNavigationReceiver 获取 navigation_expression 的接收者节点
func kotlinNavigationReceiver(node *sitter.Node) *sitter.Node {
	if node == nil || node.Type() != "navigation_expression" {
		return nil
	}
	return node.NamedChild(0)
}

// kotlinNavigationFieldName 获取 navigation_expression 的字段名称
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

// kotlinFindValueArguments 从 call_expression 查找 value_arguments 节点
// 优先通过 call_suffix 查找，兜底直接查找 value_arguments 子节点
func kotlinFindValueArguments(node *sitter.Node) *sitter.Node {
	if node == nil || node.Type() != "call_expression" {
		return nil
	}
	callSuffix := kotlinFindChild(node, "call_suffix")
	if callSuffix != nil {
		return kotlinFindChild(callSuffix, "value_arguments")
	}
	// 兜底：部分语法结构中 value_arguments 可能是 call_expression 的直接子节点
	return kotlinFindChild(node, "value_arguments")
}

// dedupeStrings 字符串去重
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
