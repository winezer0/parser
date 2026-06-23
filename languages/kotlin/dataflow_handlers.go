package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// handleKotlinPropertyDeclaration 处理 val/var 声明，创建本地变量节点和值流边
func (w *ktFlowWalker) handleKotlinPropertyDeclaration(node *sitter.Node) {
	if node == nil {
		return
	}
	varDecl := kotlinFindChild(node, "variable_declaration")
	if varDecl == nil {
		return
	}
	name := ""
	for i := 0; i < int(varDecl.NamedChildCount()); i++ {
		child := varDecl.NamedChild(i)
		if child != nil && child.Type() == "simple_identifier" {
			name = child.Content(w.src)
			break
		}
	}
	if name == "" {
		return
	}
	line := int(varDecl.StartPoint().Row) + 1
	localID := w.ensureKotlinLocalNode(name, line)
	// 查找初始化表达式：在 property_declaration 中查找非 variable_declaration 的表达式子节点
	initExpr := w.findKotlinPropertyInitExpr(node)
	for _, srcID := range w.exprSources(initExpr) {
		w.emitKotlinValueFlow(srcID, localID, line)
	}
	w.emitKotlinReturnsToExpr(initExpr, localID, line)
	w.scope.bindings[name] = []string{localID}
	if initExpr != nil {
		if receiverType := w.resolveKotlinExprType(initExpr); receiverType != "" {
			w.scope.types[name] = receiverType
		}
	}
}

// findKotlinPropertyInitExpr 在 property_declaration 中查找初始化表达式
func (w *ktFlowWalker) findKotlinPropertyInitExpr(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "variable_declaration", "modifiers", "binding_pattern_kind", "type_parameters", "getter", "setter", "type_constraints":
			continue
		}
		return child
	}
	return nil
}

// handleKotlinAssignment 处理赋值表达式
func (w *ktFlowWalker) handleKotlinAssignment(node *sitter.Node) {
	if node == nil {
		return
	}
	left := node.NamedChild(0)
	right := node.NamedChild(1)
	if left == nil || right == nil {
		return
	}
	line := int(left.StartPoint().Row) + 1
	// 处理简单变量赋值
	if left.Type() == "simple_identifier" || w.isKotlinDirectAssignIdentifier(left) {
		name := w.kotlinAssignTargetName(left)
		if name == "" {
			return
		}
		localID := w.ensureKotlinLocalNode(name, line)
		for _, srcID := range w.exprSources(right) {
			w.emitKotlinValueFlow(srcID, localID, line)
		}
		w.emitKotlinReturnsToExpr(right, localID, line)
		w.scope.bindings[name] = []string{localID}
		if receiverType := w.resolveKotlinExprType(right); receiverType != "" {
			w.scope.types[name] = receiverType
		}
		return
	}
	// 处理字段赋值（如 p.x = value）
	if fields := w.extractKotlinAssignFieldAccess(left); fields.receiver != nil && fields.fieldName != "" {
		w.emitKotlinMemberWrite(fields.receiver, fields.fieldName, line)
	}
}

// isKotlinDirectAssignIdentifier 检查是否为直接赋值的标识符
func (w *ktFlowWalker) isKotlinDirectAssignIdentifier(left *sitter.Node) bool {
	if left == nil {
		return false
	}
	if left.Type() == "directly_assignable_expression" && left.NamedChildCount() == 1 {
		child := left.NamedChild(0)
		return child != nil && child.Type() == "simple_identifier"
	}
	return false
}

// kotlinAssignTargetName 获取赋值目标的变量名称
func (w *ktFlowWalker) kotlinAssignTargetName(left *sitter.Node) string {
	if left == nil {
		return ""
	}
	if left.Type() == "simple_identifier" {
		return left.Content(w.src)
	}
	if left.Type() == "directly_assignable_expression" && left.NamedChildCount() > 0 {
		child := left.NamedChild(0)
		if child != nil && child.Type() == "simple_identifier" {
			return child.Content(w.src)
		}
	}
	return ""
}

// ktAssignFieldAccess 存储字段访问信息
type ktAssignFieldAccess struct {
	receiver  *sitter.Node
	fieldName string
}

// extractKotlinAssignFieldAccess 从赋值左侧提取字段访问信息
func (w *ktFlowWalker) extractKotlinAssignFieldAccess(left *sitter.Node) ktAssignFieldAccess {
	if left == nil {
		return ktAssignFieldAccess{}
	}
	var expr *sitter.Node
	if left.Type() == "directly_assignable_expression" {
		if left.NamedChildCount() > 0 {
			expr = left.NamedChild(0)
		}
	} else {
		expr = left
	}
	if expr == nil {
		return ktAssignFieldAccess{}
	}
	if expr.Type() == "navigation_expression" {
		receiver := kotlinNavigationReceiver(expr)
		fieldName := kotlinNavigationFieldName(expr, w.src)
		return ktAssignFieldAccess{receiver: receiver, fieldName: fieldName}
	}
	// 处理 directly_assignable_expression 中的 navigation_suffix（如 c.value = 42）
	if expr.Type() == "simple_identifier" {
		for i := 1; i < int(left.NamedChildCount()); i++ {
			suffix := left.NamedChild(i)
			if suffix == nil || suffix.Type() != "navigation_suffix" {
				continue
			}
			fieldName := ""
			for j := 0; j < int(suffix.NamedChildCount()); j++ {
				child := suffix.NamedChild(j)
				if child != nil && child.Type() == "simple_identifier" {
					fieldName = child.Content(w.src)
					break
				}
			}
			return ktAssignFieldAccess{receiver: expr, fieldName: fieldName}
		}
	}
	// 处理 _postfix_unary_expression 中的导航后缀
	if expr.Type() == "_postfix_unary_expression" {
		for i := 0; i < int(expr.NamedChildCount()); i++ {
			suffix := expr.NamedChild(i)
			if suffix != nil && suffix.Type() == "navigation_suffix" {
				receiver := expr.NamedChild(0)
				fieldName := ""
				for j := 0; j < int(suffix.NamedChildCount()); j++ {
					child := suffix.NamedChild(j)
					if child != nil && child.Type() == "simple_identifier" {
						fieldName = child.Content(w.src)
						break
					}
				}
				return ktAssignFieldAccess{receiver: receiver, fieldName: fieldName}
			}
		}
	}
	return ktAssignFieldAccess{}
}

// handleKotlinCall 处理调用表达式，发射参数边
func (w *ktFlowWalker) handleKotlinCall(node *sitter.Node) {
	if node == nil {
		return
	}
	callee := w.kotlinCallTarget(node)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	args := kotlinFindValueArguments(node)
	// 兜底：直接在 call_expression 子节点中查找 value_arguments
	if args == nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child != nil && child.Type() == "value_arguments" {
				args = child
				break
			}
		}
	}
	if args == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil || arg.Type() != "value_argument" {
			continue
		}
		argExpr := w.kotlinValueArgumentExpr(arg)
		if argExpr == nil {
			continue
		}
		for _, srcID := range w.exprSources(argExpr) {
			edge := basetypes.MakeEdge(basetypes.NodeString(srcID), callee, basetypes.EdgeArgOf, w.filePath, line)
			edge.Meta = map[string]any{basetypes.MetaArgIndex: i}
			w.result.Edges = append(w.result.Edges, edge)
		}
	}
}

// kotlinValueArgumentExpr 从 value_argument 中提取实际表达式
// 命名参数（如 func(name = value)）会跳过第一个 simple_identifier（参数名），
// 返回后续表达式；无名参数直接返回首个子表达式。
func (w *ktFlowWalker) kotlinValueArgumentExpr(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	var firstID *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "annotation" {
			continue
		}
		if child.Type() == "simple_identifier" && firstID == nil {
			firstID = child
			continue
		}
		return child
	}
	// 只有 simple_identifier 时，它本身就是参数值（无名参数场景）
	if firstID != nil {
		return firstID
	}
	return nil
}

// handleKotlinNavigationExpression 处理字段读取（跳过作为方法调用目标的情况）
func (w *ktFlowWalker) handleKotlinNavigationExpression(node *sitter.Node) {
	if node == nil {
		return
	}
	// 跳过作为方法调用的函数表达式的情况
	parent := node.Parent()
	if parent != nil && parent.Type() == "call_expression" && parent.NamedChild(0) == node {
		return
	}
	// 跳过已经是赋值左侧的情况（由 handleKotlinAssignment 处理）
	if parent != nil && parent.Type() == "assignment" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	w.emitKotlinMemberRead(node, line)
}

// handleKotlinJumpExpression 处理 return 语句中的调用返回值
func (w *ktFlowWalker) handleKotlinJumpExpression(node *sitter.Node) {
	if node == nil {
		return
	}
	text := node.Content(w.src)
	if len(text) < 6 || text[:6] != "return" {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		value := node.NamedChild(i)
		if value == nil {
			continue
		}
		call := ktUnderlyingCallExpression(value)
		if call == nil {
			continue
		}
		callee := w.kotlinCallTarget(call)
		if callee.Name == "" && callee.ID == "" {
			continue
		}
		edge := basetypes.MakeEdge(basetypes.NodeString(w.ownerID), basetypes.ToNode{NodeKind: basetypes.KindVariable, QualName: "return_of", Name: w.ownerID, IsResolved: false}, basetypes.EdgeReturnsTo, w.filePath, int(node.StartPoint().Row)+1)
		edge.Meta = map[string]any{basetypes.MetaCalleeTarget: callee.Name}
		w.result.Edges = append(w.result.Edges, edge)
	}
}

// emitKotlinMemberRead 发射字段读取边，类型解析失败时发射 unresolved 兜底边
func (w *ktFlowWalker) emitKotlinMemberRead(node *sitter.Node, line int) {
	field, receiverType := w.resolveKotlinFieldAccess(node)
	if field.id != "" && receiverType != "" {
		edge := basetypes.MakeEdge(
			basetypes.NodeString(w.ownerID),
			basetypes.ToNode{ID: field.id, IsResolved: true},
			basetypes.EdgeReads,
			w.filePath,
			line,
		)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		w.result.Edges = append(w.result.Edges, edge)
		return
	}
	receiverNode := kotlinNavigationReceiver(node)
	fieldName := kotlinNavigationFieldName(node, w.src)
	if receiverNode == nil || fieldName == "" {
		return
	}
	receiverText := receiverNode.Content(w.src)
	if receiverText == "" {
		return
	}
	refName := receiverText + "." + fieldName
	if receiverType != "" {
		refName = receiverType + "." + fieldName
	}
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From:       basetypes.NodeString(w.ownerID),
		To:         basetypes.MakeToNodeUNRESOLVED(refName).ToNodeID(),
		Kind:       basetypes.EdgeReads,
		SourceFile: w.filePath,
		Line:       line,
	})
}

// emitKotlinMemberWrite 发射字段写入边，类型解析失败时发射 unresolved 兜底边
func (w *ktFlowWalker) emitKotlinMemberWrite(receiver *sitter.Node, fieldName string, line int) {
	receiverType := w.resolveKotlinExprType(receiver)
	if receiverType != "" {
		if field, ok := w.fieldIndex[receiverType+"::"+fieldName]; ok && field.id != "" {
			edge := basetypes.MakeEdge(
				basetypes.NodeString(w.ownerID),
				basetypes.ToNode{ID: field.id, IsResolved: true},
				basetypes.EdgeWrites,
				w.filePath,
				line,
			)
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
			w.result.Edges = append(w.result.Edges, edge)
			return
		}
	}
	receiverText := ""
	if receiver != nil {
		receiverText = receiver.Content(w.src)
	}
	if receiverText == "" || fieldName == "" {
		return
	}
	refName := receiverText + "." + fieldName
	if receiverType != "" {
		refName = receiverType + "." + fieldName
	}
	w.result.Edges = append(w.result.Edges, &basetypes.Edge{
		From:       basetypes.NodeString(w.ownerID),
		To:         basetypes.MakeToNodeUNRESOLVED(refName).ToNodeID(),
		Kind:       basetypes.EdgeWrites,
		SourceFile: w.filePath,
		Line:       line,
	})
}
