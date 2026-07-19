package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// bindLocal 计算规范的本地绑定 ID，注册到 scope，并在首次见到时发射 KindLocal 节点
// col 为标识符在源码中的起始列号（0-based），用于生成精确的节点 ID
func (w *goFlowWalker) bindLocal(name string, line int, col int) string {
	id := w.localID(name, line, col)
	w.scope.bindings[name] = []string{id}
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, EndLine: line, Language: basetypes.LanguageGo,
	}
	w.em.Result.AddNode(w.em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: id, To: w.ownerID, Kind: basetypes.EdgeMemberOf,
		SourceFile: w.filePath, Line: line, Origin: basetypes.OriginASTResolved,
	}
	w.em.Result.AddEdge(w.em.PrepareEdge(edge))
	return id
}

// localID 返回本地绑定的合成 ID，传入列号以生成精确标识
func (w *goFlowWalker) localID(name string, line int, col int) string {
	return basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, StartCol: col, IsResolved: false}, w.em.Context)
}

// walk 遍历 AST 节点
func (w *goFlowWalker) walk(n *sitter.Node) {
	if n == nil {
		return
	}
	switch n.Type() {
	case "func_literal":
		return
	case "short_var_declaration":
		w.handleShortVarDecl(n)
		return
	case "var_spec":
		w.handleVarSpec(n)
		return
	case "assignment_statement":
		w.handleAssignment(n)
		return
	case "return_statement":
		w.handleReturn(n)
		return
	case "range_clause":
		w.handleRangeClause(n)
		return
	case "call_expression":
		w.handleCall(n, nil)
		return
	case "send_statement":
		w.handler.emitGoChannelEdges(w.ownerID, n, w.src, w.filePath, w.em)
		return
	case "unary_expression":
		if w.tryHandleRecvExpr(n) {
			return
		}
		// 非接收表达式，遍历子节点
	case "communication_case":
		// select 语句中的 communication_case 需要显式处理其通信操作
		// 包含 send_statement（ch <- v）或 receive_statement（v := <-ch / <-ch）
		comm := n.ChildByFieldName("communication")
		if comm != nil {
			w.walk(comm)
		}
		// 遍历其他命名子节点（如 statement_list 函数体）以继续数据流追踪
		// 注意：ChildByFieldName 和 NamedChild 返回不同的 *Node 包装实例，
		// 必须用 Equal() 而非 != 来避免重复遍历
		for i := 0; i < int(n.NamedChildCount()); i++ {
			child := n.NamedChild(i)
			if comm == nil || !child.Equal(comm) {
				w.walk(child)
			}
		}
		return
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		w.walk(n.NamedChild(i))
	}
}

func (w *goFlowWalker) handleShortVarDecl(n *sitter.Node) {
	left := n.ChildByFieldName("left")
	right := n.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	w.bindAssignment(left, right, true, int(n.StartPoint().Row)+1)
}

func (w *goFlowWalker) handleAssignment(n *sitter.Node) {
	left := n.ChildByFieldName("left")
	right := n.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	w.bindAssignment(left, right, false, int(n.StartPoint().Row)+1)
}

func (w *goFlowWalker) handleVarSpec(n *sitter.Node) {
	nameNode := n.ChildByFieldName("name")
	value := n.ChildByFieldName("value")
	if nameNode == nil || value == nil {
		return
	}
	w.bindAssignment(nameNode, value, true, int(n.StartPoint().Row)+1)
}

// bindAssignment 是 short_var、var_spec 和普通赋值的共享 LHS↔RHS 处理器
func (w *goFlowWalker) bindAssignment(left, right *sitter.Node, decl bool, line int) {
	leftItems := w.expressionList(left)
	rightItems := w.expressionList(right)

	if len(rightItems) == 1 && rightItems[0].Type() == "call_expression" {
		callExpr := rightItems[0]
		lhsLocals := make([]string, 0, len(leftItems))
		for _, lhs := range leftItems {
			id, ok := w.declareTarget(lhs, decl, line)
			if !ok {
				lhsLocals = append(lhsLocals, "")
				continue
			}
			lhsLocals = append(lhsLocals, id)
		}
		w.handleCall(callExpr, lhsLocals)
		return
	}

	for i, lhs := range leftItems {
		var rhsSources []string
		if i < len(rightItems) {
			rhsSources = w.exprSources(rightItems[i])
		}
		lhsID, ok := w.declareTarget(lhs, decl, line)
		if !ok {
			continue
		}
		for _, src := range rhsSources {
			if src == "" || src == lhsID {
				continue
			}
			w.emitValueFlow(src, lhsID, line)
		}
	}
}

// declareTarget 解释单个 LHS 项
func (w *goFlowWalker) declareTarget(lhs *sitter.Node, decl bool, line int) (string, bool) {
	if lhs == nil {
		return "", false
	}
	switch lhs.Type() {
	case "identifier":
		name := lhs.Content(w.src)
		if name == "" || name == "_" {
			return "", false
		}
		return w.bindLocal(name, line, int(lhs.StartPoint().Column)), true
	case "selector_expression":
		field := lhs.ChildByFieldName("field")
		if field == nil {
			return "", false
		}
		fieldName := field.Content(w.src)
		if fieldName == "" {
			return "", false
		}
		return basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: fieldName, TypeName: "*", IsResolved: false}, w.em.Context), true
	case "index_expression":
		operand := lhs.ChildByFieldName("operand")
		if operand == nil {
			return "", false
		}
		srcs := w.exprSources(operand)
		if len(srcs) == 0 {
			return "", false
		}
		return srcs[0], true
	}
	if !decl {
		return "", false
	}
	return "", false
}

func (w *goFlowWalker) expressionList(n *sitter.Node) []*sitter.Node {
	if n == nil {
		return nil
	}
	if n.Type() != "expression_list" {
		return []*sitter.Node{n}
	}
	out := make([]*sitter.Node, 0, n.NamedChildCount())
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}

func (w *goFlowWalker) handleReturn(n *sitter.Node) {
	if n == nil {
		return
	}
	var exprs []*sitter.Node
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "expression_list" {
			for j := 0; j < int(c.NamedChildCount()); j++ {
				e := c.NamedChild(j)
				if e != nil {
					exprs = append(exprs, e)
				}
			}
		} else {
			exprs = append(exprs, c)
		}
	}
	for i, e := range exprs {
		sources := w.exprSources(e)
		for _, src := range sources {
			if src == "" {
				continue
			}
			edge := &basetypes.Edge{
				From: src, To: w.ownerID, Kind: basetypes.EdgeValueFlow,
				SourceFile: w.filePath, Line: int(e.StartPoint().Row) + 1,
				Origin: basetypes.OriginASTResolved,
				Meta:   map[string]any{basetypes.MetaReturnPosition: i},
			}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
		}
	}
}

func (w *goFlowWalker) handleRangeClause(n *sitter.Node) {
	left := n.ChildByFieldName("left")
	right := n.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	rhsSources := w.exprSources(right)
	line := int(n.StartPoint().Row) + 1
	leftItems := w.expressionList(left)
	for _, lhs := range leftItems {
		if lhs == nil || lhs.Type() != "identifier" {
			continue
		}
		name := lhs.Content(w.src)
		if name == "" || name == "_" {
			continue
		}
		id := w.bindLocal(name, line, int(lhs.StartPoint().Column))
		for _, src := range rhsSources {
			if src == "" || src == id {
				continue
			}
			w.emitValueFlow(src, id, line)
		}
	}
}

// tryHandleRecvExpr 检测 unary_expression 是否为通道接收（<-ch）
// 是则发射 EdgeRecvs 边并返回 true，否则返回 false
func (w *goFlowWalker) tryHandleRecvExpr(n *sitter.Node) bool {
	op := n.ChildByFieldName("operator")
	if op == nil || op.Content(w.src) != "<-" {
		return false
	}
	w.handler.emitGoChannelEdges(w.ownerID, n, w.src, w.filePath, w.em)
	return true
}
