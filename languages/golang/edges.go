package golang

import (
	"bytes"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// goFuncBody 获取函数体节点
func goFuncBody(declNode *sitter.Node) *sitter.Node {
	if declNode == nil {
		return nil
	}
	return declNode.ChildByFieldName("body")
}

// goFuncSingleReturnLiteral 检查函数体是否为单个返回字符串字面量
func goFuncSingleReturnLiteral(declNode *sitter.Node, src []byte) (string, bool) {
	if declNode == nil {
		return "", false
	}
	body := declNode.ChildByFieldName("body")
	if body == nil || body.Type() != "block" {
		return "", false
	}
	stmtParent := body
	if body.NamedChildCount() == 1 {
		if only := body.NamedChild(0); only != nil && only.Type() == "statement_list" {
			stmtParent = only
		}
	}
	var ret *sitter.Node
	stmts := 0
	for i := 0; i < int(stmtParent.NamedChildCount()); i++ {
		c := stmtParent.NamedChild(i)
		if c == nil || c.Type() == "comment" {
			continue
		}
		stmts++
		if c.Type() == "return_statement" {
			ret = c
		}
	}
	if stmts != 1 || ret == nil {
		return "", false
	}
	var expr *sitter.Node
	for i := 0; i < int(ret.NamedChildCount()); i++ {
		n := ret.NamedChild(i)
		if n == nil {
			continue
		}
		if n.Type() == "expression_list" {
			if n.NamedChildCount() != 1 {
				return "", false
			}
			expr = n.NamedChild(0)
		} else {
			expr = n
		}
	}
	if expr == nil {
		return "", false
	}
	switch expr.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		t := expr.Content(src)
		if len(t) >= 2 && (t[0] == '"' || t[0] == '`') {
			return t[1 : len(t)-1], true
		}
		return t, true
	}
	return "", false
}

// recordShortVarType 记录短变量声明的类型推断
func (h *GoHandler) recordShortVarType(m prequery.QueryResult, src []byte, tenv typeEnv) {
	nameCap := m.Captures["svar.name"]
	if nameCap == nil || nameCap.Text == "" || nameCap.Text == "_" {
		return
	}
	valueCap := m.Captures["svar.value"]
	if valueCap == nil || valueCap.Node == nil {
		return
	}
	typeName := inferTypeFromGoExpr(valueCap.Node, src)
	if typeName != "" {
		tenv[nameCap.Text] = typeName
	}
}

// emitGoThrowsEdges 发射 throws 边（使用 ToNode）
func (h *GoHandler) emitGoThrowsEdges(node *basetypes.Node, resultCap *prequery.CapturedNode, filePath string, em *basetypes.NodeEmitter) {
	if resultCap == nil || resultCap.Text == "" {
		return
	}
	errType := parseLastReturnTypeForError(resultCap.Text)
	if errType == "" {
		return
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	node.Meta[basetypes.MetaThrowsError] = true
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: errType, Language: basetypes.LanguageGo, IsResolved: false}
	edge := basetypes.MakeEdge(node.ID, toNode, basetypes.EdgeThrows, filePath, node.StartLine)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdgeObj(edge))
}

// recordGoGRPCStubVar 记录 gRPC 桩变量
func (h *GoHandler) recordGoGRPCStubVar(m prequery.QueryResult, src []byte, grpcStubVars map[string]string) {
	nameCap := m.Captures["svar.name"]
	valueCap := m.Captures["svar.value"]
	if nameCap == nil || valueCap == nil || valueCap.Node == nil {
		return
	}
	if valueCap.Node.Type() == "call_expression" {
		funcNode := valueCap.Node.ChildByFieldName("function")
		if funcNode != nil && funcNode.Type() == "selector_expression" {
			field := funcNode.ChildByFieldName("field")
			if field != nil {
				name := field.Content(src)
				if strings.HasPrefix(name, "New") && strings.HasSuffix(name, "Client") {
					svc := strings.TrimPrefix(name, "New")
					svc = strings.TrimSuffix(svc, "Client")
					grpcStubVars[nameCap.Text] = svc
				}
			}
		}
	}
}

// goGRPCStubService 检查选择器调用是否为 gRPC 桩调用
func goGRPCStubService(c goDeferredCall, grpcStubVars map[string]string) (string, bool) {
	if !c.isSelector {
		return "", false
	}
	svc, ok := grpcStubVars[c.receiver]
	if !ok {
		return "", false
	}
	return svc, true
}

// ownReceiverField 检查接收器是否为自身字段的引用
func ownReceiverField(receiver, recvName string) (string, bool) {
	if !strings.HasPrefix(receiver, recvName+".") {
		return "", false
	}
	field := strings.TrimPrefix(receiver, recvName+".")
	if strings.Contains(field, ".") || strings.Contains(field, "(") {
		return "", false
	}
	return field, true
}

// goConstLiteralValue 从 const_spec 提取字符串或数值字面量值
func goConstLiteralValue(constSpec *sitter.Node, name string, src []byte) (string, bool) {
	if constSpec == nil {
		return "", false
	}
	spec := constSpec
	if spec.Type() != "const_spec" {
		var found, only *sitter.Node
		count := 0
		for i := 0; i < int(spec.NamedChildCount()); i++ {
			c := spec.NamedChild(i)
			if c == nil || c.Type() != "const_spec" {
				continue
			}
			count++
			only = c
			if nameNode := c.ChildByFieldName("name"); nameNode != nil && nameNode.Content(src) == name {
				found = c
				break
			}
		}
		switch {
		case found != nil:
			spec = found
		case count == 1 && only != nil:
			spec = only
		default:
			return "", false
		}
	}
	valueList := spec.ChildByFieldName("value")
	if valueList == nil || valueList.NamedChildCount() != 1 {
		return "", false
	}
	v := valueList.NamedChild(0)
	if v == nil {
		return "", false
	}
	switch v.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		return goTemporalNameFromExpr(v, src), true
	case "int_literal", "float_literal":
		return v.Content(src), true
	}
	return "", false
}

// goConstRefName 提取常量别名的目标常量名
func goConstRefName(constSpec *sitter.Node, name string, src []byte) (string, bool) {
	if constSpec == nil {
		return "", false
	}
	for i := 0; i < int(constSpec.NamedChildCount()); i++ {
		spec := constSpec.NamedChild(i)
		if spec == nil || spec.Type() != "const_spec" {
			continue
		}
		nameNode := spec.ChildByFieldName("name")
		if nameNode == nil || nameNode.Content(src) != name {
			continue
		}
		val := spec.ChildByFieldName("value")
		if val == nil {
			return "", false
		}
		expr := val
		if val.Type() == "expression_list" {
			expr = val.NamedChild(0)
		}
		if expr == nil || expr.Type() != "identifier" {
			return "", false
		}
		ref := expr.Content(src)
		if ref == "" || ref == name {
			return "", false
		}
		return ref, true
	}
	return "", false
}

// scanGoPragmas 扫描 Go pragma 注释
// 在函数/方法定义行之前查找 //go:xxx 指令并记录到 Meta[basetypes.MetaPragmas]
func (h *GoHandler) scanGoPragmas(src []byte, line int, node *basetypes.Node) {
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	lines := bytes.Split(src, []byte("\n"))
	// 从 line-1 行开始向上扫描，收集连续的 //go: 注释
	// line 是 0-based，函数定义所在行
	var pragmas []string
	for i := line - 1; i >= 0; i-- {
		if i >= len(lines) {
			continue
		}
		trimmed := bytes.TrimSpace(lines[i])
		if len(trimmed) == 0 {
			break
		}
		if bytes.HasPrefix(trimmed, []byte("//go:")) {
			directive := strings.TrimSpace(string(trimmed[5:]))
			if directive != "" {
				pragmas = append(pragmas, directive)
			}
		} else if bytes.HasPrefix(trimmed, []byte("//")) || bytes.HasPrefix(trimmed, []byte("/*")) {
			// Regular comment — keep scanning (pragmas are usually on consecutive comment lines)
			continue
		} else {
			break
		}
	}
	if len(pragmas) > 0 {
		// Reverse so they are in source order (we scanned upward)
		for i, j := 0, len(pragmas)-1; i < j; i, j = i+1, j-1 {
			pragmas[i], pragmas[j] = pragmas[j], pragmas[i]
		}
		node.Meta[basetypes.MetaPragmas] = pragmas
	}
}

// resolveConstAliasChain 常量别名链定长点解析
// const X = Y, Y = "literal" → X 的值直接解析为 "literal"
// 在 emitConst 末尾调用，确保同一文件内常量别名链可解析到最终字面量
func (h *GoHandler) resolveConstAliasChain(result *basetypes.ExtractionResult) {
	if len(result.ConstValues) < 2 {
		return
	}
	// 构建 NodeID → ConstValue 索引
	byID := make(map[string]*basetypes.ConstValue, len(result.ConstValues))
	for i := range result.ConstValues {
		byID[result.ConstValues[i].NodeID] = result.ConstValues[i]
	}
	// 构建 Name → NodeID 索引（同一文件内的常量名查找）
	nameToID := make(map[string]string)
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindConstant {
			nameToID[n.Name] = n.ID
		}
	}
	// 定长点迭代，最多 10 轮防止循环引用死循环
	for iter := 0; iter < 10; iter++ {
		changed := false
		for _, cv := range result.ConstValues {
			if !isConstRefName(cv.Value) {
				continue
			}
			targetID, ok := nameToID[cv.Value]
			if !ok {
				continue
			}
			target, ok := byID[targetID]
			if !ok || isConstRefName(target.Value) {
				continue
			}
			cv.Value = target.Value
			changed = true
		}
		if !changed {
			break
		}
	}
}

// isConstRefName 判断值是否为常量引用名（非字面量值）
func isConstRefName(v string) bool {
	if len(v) == 0 {
		return false
	}
	if v[0] == '"' || v[0] == '\'' {
		return false
	}
	if v[0] >= '0' && v[0] <= '9' {
		return false
	}
	if v == "true" || v == "false" {
		return false
	}
	return true
}
