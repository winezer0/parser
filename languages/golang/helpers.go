package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractReceiverName 从 Go 接收器参数列表中提取接收器名称
// 例如: "(s *Server)" -> "s", "(Server)" -> "" (无名)
func extractReceiverName(receiver string) string {
	receiver = strings.Trim(receiver, "()")
	parts := strings.Fields(receiver)
	if len(parts) < 2 {
		return ""
	}
	name := parts[0]
	if name == "" || name == "_" {
		return ""
	}
	return name
}

// extractReceiverType 从 Go 接收器参数列表中提取类型名称（去除指针前缀）
// 例如: "(s *Server)" -> "Server", "(s Server)" -> "Server"
func extractReceiverType(receiver string) string {
	receiver = strings.Trim(receiver, "()")
	parts := strings.Fields(receiver)
	if len(parts) == 0 {
		return ""
	}
	typePart := parts[len(parts)-1]
	typePart = strings.TrimPrefix(typePart, "*")
	return typePart
}

// receiverIsPtr 判断接收器是否为指针类型
// 例如: "(s *Server)" -> true, "(s Server)" -> false
func receiverIsPtr(receiver string) bool {
	receiver = strings.Trim(receiver, "()")
	parts := strings.Fields(receiver)
	if len(parts) == 0 {
		return false
	}
	return strings.HasPrefix(parts[len(parts)-1], "*")
}

// extractGoParamTypes 遍历 parameter_list AST 节点并返回
// 参数名称到其声明类型的映射
func extractGoParamTypes(paramList *sitter.Node, src []byte) map[string]string {
	if paramList == nil {
		return nil
	}
	out := map[string]string{}
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		decl := paramList.NamedChild(i)
		if decl == nil {
			continue
		}
		t := decl.Type()
		if t != "parameter_declaration" && t != "variadic_parameter_declaration" {
			continue
		}
		typeNode := decl.ChildByFieldName("type")
		if typeNode == nil {
			continue
		}
		typeName := normalizeGoTypeName(typeNode.Content(src))
		if typeName == "" {
			continue
		}
		for j := 0; j < int(decl.NamedChildCount()); j++ {
			c := decl.NamedChild(j)
			if c == nil || c == typeNode {
				continue
			}
			if c.Type() == "identifier" {
				name := c.Content(src)
				if name == "" || name == "_" {
					continue
				}
				out[name] = typeName
			}
		}
	}
	return out
}

// extractGoParamNames 返回参数列表中声明的所有参数名称集合
func extractGoParamNames(paramList *sitter.Node, src []byte) map[string]bool {
	if paramList == nil {
		return nil
	}
	out := map[string]bool{}
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		decl := paramList.NamedChild(i)
		if decl == nil {
			continue
		}
		if t := decl.Type(); t != "parameter_declaration" && t != "variadic_parameter_declaration" {
			continue
		}
		typeNode := decl.ChildByFieldName("type")
		for j := 0; j < int(decl.NamedChildCount()); j++ {
			c := decl.NamedChild(j)
			if c == nil || c == typeNode {
				continue
			}
			if c.Type() == "identifier" {
				out[c.Content(src)] = true
			}
		}
	}
	return out
}

// extractInterfaceMethods 遍历 interface_type 节点的子节点
// 并返回所有 method_spec / method_elem 条目的名称
func extractInterfaceMethods(ifaceNode *sitter.Node, src []byte) []string {
	var methods []string
	for i := 0; i < int(ifaceNode.NamedChildCount()); i++ {
		child := ifaceNode.NamedChild(i)
		if child.Type() == "method_elem" || child.Type() == "method_spec" {
			for j := 0; j < int(child.NamedChildCount()); j++ {
				nameNode := child.NamedChild(j)
				if nameNode.Type() == "field_identifier" {
					methods = append(methods, nameNode.Content(src))
					break
				}
			}
		}
	}
	return methods
}

// extractEmbeddedInterfaceTypes 遍历 interface_type 节点并返回
// 嵌入接口引用的规范化名称列表
func extractEmbeddedInterfaceTypes(ifaceNode *sitter.Node, src []byte) []string {
	var out []string
	visit := func(n *sitter.Node) {
		if n == nil {
			return
		}
		switch n.Type() {
		case "type_identifier", "qualified_type", "generic_type":
			if t := canonicalizeGoTypeRef(n.Content(src)); t != "" {
				out = append(out, t)
			}
		}
	}
	for i := 0; i < int(ifaceNode.NamedChildCount()); i++ {
		child := ifaceNode.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_elem":
			for j := 0; j < int(child.NamedChildCount()); j++ {
				visit(child.NamedChild(j))
			}
		case "type_identifier", "qualified_type", "generic_type":
			visit(child)
		}
	}
	return out
}

// canonicalizeGoTypeRef 规范化 Go 类型引用，用于边的目标解析
func canonicalizeGoTypeRef(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, "*")
	s = strings.TrimPrefix(s, "[]")
	if i := strings.LastIndex(s, "."); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.Index(s, "["); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// isExternalGoImport 判断导入路径是否为外部包（非标准库）
func isExternalGoImport(path string) bool {
	if path == "" {
		return false
	}
	first := path
	if i := strings.Index(path, "/"); i >= 0 {
		first = path[:i]
	}
	return strings.Contains(first, ".")
}

// parseLastReturnTypeForError 从 Go 返回类型表达式中提取最后一个标识符
// 当它看起来像 error 类型时返回
func parseLastReturnTypeForError(result string) string {
	s := strings.TrimSpace(result)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = s[1 : len(s)-1]
	}
	parts := strings.Split(s, ",")
	last := strings.TrimSpace(parts[len(parts)-1])
	if last == "" {
		return ""
	}
	last = strings.TrimPrefix(last, "*")
	if i := strings.LastIndex(last, "."); i >= 0 {
		last = last[i+1:]
	}
	if i := strings.Index(last, "["); i >= 0 {
		last = last[:i]
	}
	last = strings.TrimSpace(last)
	if last == "error" {
		return "error"
	}
	if strings.HasSuffix(last, "Error") || strings.HasSuffix(last, "Err") {
		return last
	}
	return ""
}

// containsGoIotaBlock 检查 const_declaration 的源文本是否包含 iota 标识符
func containsGoIotaBlock(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i+4 <= len(text); i++ {
		if text[i:i+4] != "iota" {
			continue
		}
		before := byte(' ')
		if i > 0 {
			before = text[i-1]
		}
		after := byte(' ')
		if i+4 < len(text) {
			after = text[i+4]
		}
		if !isGoIdentByte(before) && !isGoIdentByte(after) {
			return true
		}
	}
	return false
}

// isGoIdentByte 判断字节是否为 Go 标识符字符
func isGoIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// isGoBuiltinOrKeyword 判断名称是否为 Go 内置标识符或关键字
func isGoBuiltinOrKeyword(name string) bool {
	switch name {
	case "true", "false", "nil", "iota",
		"break", "case", "chan", "const", "continue", "default",
		"defer", "else", "fallthrough", "for", "func", "go",
		"goto", "if", "import", "interface", "map", "package",
		"range", "return", "select", "struct", "switch", "type", "var",
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		"float32", "float64", "complex64", "complex128",
		"string", "bool", "byte", "rune", "error", "any", "comparable",
		"print", "println", "panic", "recover", "append", "cap",
		"clear", "close", "complex", "copy", "delete", "imag",
		"len", "make", "max", "min", "new", "real":
		return true
	}
	return false
}

// disambiguateID 通过 ID 去重来避免重复（标准 NODE 格式已编码 StartLine，冲突几乎不会发生）
func disambiguateID(seen map[string]bool, baseID string, _ int) (string, bool) {
	if !seen[baseID] {
		seen[baseID] = true
		return baseID, true
	}
	return "", false
}

// isGoroutineSpawn 检查调用表达式是否为 goroutine 启动
func isGoroutineSpawn(callNode *sitter.Node) bool {
	if callNode == nil {
		return false
	}
	parent := callNode.Parent()
	if parent == nil {
		return false
	}
	// go_statement 包含调用表达式
	return parent.Type() == "go_statement"
}

// buildFuncSignature 构建函数签名字符串
func buildFuncSignature(name string, params, result *prequery.CapturedNode) string {
	sig := "func " + name
	if params != nil {
		sig += "(" + stripNewlines(params.Text) + ")"
	}
	if result != nil {
		sig += " " + stripNewlines(result.Text)
	}
	return sig
}

// stripNewlines 去除字符串中的换行符并压缩空白
func stripNewlines(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.TrimSpace(s)
}

// importPathValues 从别名→路径映射中提取所有路径值
func importPathValues(imports map[string]string) []string {
	var paths []string
	for _, p := range imports {
		paths = append(paths, p)
	}
	return paths
}

// disambiguateIDSimple 简单的 ID 去重版本
func disambiguateIDSimple(seen map[string]bool, baseID string, _ int) (string, bool) {
	if !seen[baseID] {
		seen[baseID] = true
		return baseID, true
	}
	return "", false
}

// goParamNodeID 返回 Go 参数节点的规范 ID
func goParamNodeID(name string, _ int, filePath string, line int) string {
	return basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: filePath, StartLine: line, IsResolved: false}.ToNodeID()
}

// goFuncBodyForNode 从 AST 根节点中查找函数体
func goFuncBodyForNode(node *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	if root == nil || node == nil {
		return nil
	}
	// 根据节点的起始行在 AST 中找到对应的函数/方法声明
	var result *sitter.Node
	var walkFn func(n *sitter.Node)
	walkFn = func(n *sitter.Node) {
		if n == nil || result != nil {
			return
		}
		switch n.Type() {
		case "function_declaration":
			if int(n.StartPoint().Row)+1 == node.StartLine {
				result = n.ChildByFieldName("body")
			}
		case "method_declaration":
			if int(n.StartPoint().Row)+1 == node.StartLine {
				result = n.ChildByFieldName("body")
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walkFn(n.NamedChild(i))
		}
	}
	walkFn(root)
	return result
}

// findGoTypeNodeInAST 从 AST 根节点查找指定名称的类型定义节点。
// 在 Go 中，类型定义都在 source_file 顶层的 type_declaration 内。
// 返回节点指针、起始行（0基）、起始列（0基）、节点种类（KindType/KindInterface）。
func findGoTypeNodeInAST(root *sitter.Node, name string, src []byte) (*sitter.Node, int, int, basetypes.NodeKind) {
	if root == nil || name == "" {
		return nil, 0, 0, ""
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil || child.Type() != "type_declaration" {
			continue
		}
		for j := 0; j < int(child.NamedChildCount()); j++ {
			spec := child.NamedChild(j)
			if spec == nil || spec.Type() != "type_spec" {
				continue
			}
			nameNode := spec.ChildByFieldName("name")
			if nameNode == nil {
				continue
			}
			if nameNode.Content(src) != name {
				continue
			}
			typeNode := spec.ChildByFieldName("type")
			kind := basetypes.KindType
			if typeNode != nil && typeNode.Type() == "interface_type" {
				kind = basetypes.KindInterface
			}
			return spec, int(spec.StartPoint().Row), int(spec.StartPoint().Column), kind
		}
	}
	return nil, 0, 0, ""
}
