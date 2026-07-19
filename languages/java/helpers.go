package java

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- 辅助函数 ---

// findEnclosingJavaContainer 查找最近的外层容器（类/接口/枚举）
func findEnclosingJavaContainer(node *sitter.Node, containerType string) *sitter.Node {
	if node == nil {
		return nil
	}
	for p := node.Parent(); p != nil; p = p.Parent() {
		if p.Type() == containerType {
			return p
		}
	}
	return nil
}

// findEnclosingJavaContainerAny 查找最近的外层容器（匹配任意类型）
func findEnclosingJavaContainerAny(n *sitter.Node, types ...string) *sitter.Node {
	if n == nil {
		return nil
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		pt := p.Type()
		for _, t := range types {
			if pt == t {
				return p
			}
		}
	}
	return nil
}

// javaIdentifierName 获取节点的 name 字段内容
func javaIdentifierName(declNode *sitter.Node, src []byte) string {
	if declNode == nil {
		return ""
	}
	nameNode := declNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

// normalizeJavaTypeName 标准化 Java 类型名称，去除泛型和数组标记
func normalizeJavaTypeName(t string) string {
	t = strings.TrimSpace(t)
	// 移除数组后缀
	t = strings.TrimSuffix(t, "[]")
	// 移除泛型
	if idx := strings.Index(t, "<"); idx > 0 {
		t = t[:idx]
	}
	// 跳过 Java 原始类型和常见非类类型
	switch t {
	case "int", "long", "short", "byte", "float", "double", "boolean", "char", "void", "var", "String":
		return ""
	}
	if t == "" || (t[0] >= 'a' && t[0] <= 'z') {
		return "" // 跳过小写类型名（原始类型）
	}
	return t
}

func (h *JavaHandler) resolveJavaCallReceiverType(receiver string, tenv typeEnv, result *basetypes.ExtractionResult) string {
	if recvType, ok := tenv[receiver]; ok {
		return recvType
	}
	if strings.Contains(receiver, ".") || strings.Contains(receiver, "(") {
		if chainType := langutils.ResolveChainType(receiver, tenv, result); chainType != "" {
			return chainType
		}
	}
	return javaReceiverRootType(receiver)
}

func javaReceiverRootType(receiver string) string {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" {
		return ""
	}
	if strings.HasPrefix(receiver, "new ") {
		return javaNewReceiverType(receiver)
	}
	if idx := strings.Index(receiver, "."); idx >= 0 {
		receiver = receiver[:idx]
	}
	return normalizeJavaTypeName(receiver)
}

func javaNewReceiverType(receiver string) string {
	receiver = strings.TrimSpace(strings.TrimPrefix(receiver, "new "))
	if idx := strings.Index(receiver, "("); idx >= 0 {
		receiver = receiver[:idx]
	}
	return normalizeJavaTypeName(receiver)
}

// javaParamsSource 获取方法或构造函数的参数源码文本
func javaParamsSource(methodNode *sitter.Node, src []byte) string {
	if methodNode == nil {
		return ""
	}
	for i := 0; i < int(methodNode.NamedChildCount()); i++ {
		c := methodNode.NamedChild(i)
		if c != nil && c.Type() == "formal_parameters" {
			return c.Content(src)
		}
	}
	return ""
}

// extractJavaVisibility 提取 Java 访问修饰符
func extractJavaVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return "package"
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		c := node.Child(i)
		if c == nil || c.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(c.ChildCount()); j++ {
			tok := c.Child(j)
			if tok == nil {
				continue
			}
			switch tok.Type() {
			case "public":
				return "public"
			case "private":
				return "private"
			case "protected":
				return "protected"
			}
		}
	}
	return "package"
}

// extractJavaDoc 提取 Java 文档注释
func extractJavaDoc(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	// 查找前一个兄弟节点是否为注释
	prev := node.PrevSibling()
	if prev != nil && prev.Type() == "comment" {
		return prev.Content(src)
	}
	return ""
}

// isJavaPrimitive 判断是否为 Java 原始类型
func isJavaPrimitive(t string) bool {
	switch t {
	case "int", "long", "short", "byte", "float", "double", "boolean", "char", "void":
		return true
	}
	return false
}

// canonicalizeJavaTypeRef 标准化 Java 类型引用
func canonicalizeJavaTypeRef(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// 移除泛型参数
	if idx := strings.Index(raw, "<"); idx > 0 {
		raw = raw[:idx]
	}
	// 移除数组标记
	raw = strings.TrimSuffix(raw, "[]")
	// 提取简单类名（去掉包前缀）
	if idx := strings.LastIndex(raw, "."); idx > 0 {
		raw = raw[idx+1:]
	}
	return raw
}

// toLowerableSet 创建一个可选小写的字符串集合
func toLowerableSet(in []string, lower bool) map[string]bool {
	if len(in) == 0 {
		return nil
	}
	m := make(map[string]bool, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			if lower {
				s = strings.ToLower(s)
			}
			m[s] = true
		}
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

// inferTypeFromJavaNewExpr 从 new 表达式推断类型
func inferTypeFromJavaNewExpr(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	// 查找 type 子节点
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "type_identifier" {
			return c.Content(src)
		}
		if c.Type() == "generic_type" {
			if c.NamedChildCount() > 0 {
				return c.NamedChild(0).Content(src)
			}
		}
	}
	return ""
}

// javaStringLiteralText 获取字符串字面量的文本内容
func javaStringLiteralText(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	// 移除引号
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		return text[1 : len(text)-1]
	}
	return text
}

// javaIsStaticFinal 判断字段是否为 static final
func javaIsStaticFinal(decl *sitter.Node, src []byte) bool {
	if decl == nil {
		return false
	}
	hasStatic, hasFinal := false, false
	for i := 0; i < int(decl.ChildCount()); i++ {
		c := decl.Child(i)
		if c == nil || c.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(c.ChildCount()); j++ {
			switch c.Child(j).Type() {
			case "static":
				hasStatic = true
			case "final":
				hasFinal = true
			}
		}
	}
	return hasStatic && hasFinal
}

// javaStaticFinalStringValue 提取 static final String 字段的字符串值
func javaStaticFinalStringValue(decl *sitter.Node, src []byte) (string, bool) {
	if decl == nil {
		return "", false
	}
	if !javaIsStaticFinal(decl, src) {
		return "", false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c == nil || c.Type() != "variable_declarator" {
			continue
		}
		if val := c.ChildByFieldName("value"); val != nil && val.Type() == "string_literal" {
			return javaStringLiteralText(val, src), true
		}
	}
	return "", false
}

// javaMethodHasAnnotation 判断方法是否带有指定注解
func javaMethodHasAnnotation(methodNode *sitter.Node, src []byte, name string) bool {
	for i := 0; i < int(methodNode.NamedChildCount()); i++ {
		c := methodNode.NamedChild(i)
		if c == nil || c.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(c.NamedChildCount()); j++ {
			m := c.NamedChild(j)
			if m == nil {
				continue
			}
			if m.Type() != "marker_annotation" && m.Type() != "annotation" {
				continue
			}
			nameNode := m.ChildByFieldName("name")
			if nameNode != nil && nameNode.Content(src) == name {
				return true
			}
		}
	}
	return false
}

func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	return langutils.BuildFuncRanges(result)
}

func findEnclosingFunc(ranges []funcRange, line int) string {
	return langutils.FindEnclosingFunc(ranges, line)
}

func stampScopePkg(result *basetypes.ExtractionResult, pkg string) {
	if pkg == "" {
		return
	}
	for _, n := range result.Nodes {
		if n == nil {
			continue
		}
		switch n.Kind {
		case basetypes.KindType, basetypes.KindInterface, basetypes.KindMethod, basetypes.KindField,
			basetypes.KindConstant, basetypes.KindVariable, basetypes.KindEnumMember:
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaScopePkg] = pkg
		}
	}
}

func collectJavaImportMap(root *sitter.Node, src []byte) map[string]string {
	imports := make(map[string]string)
	for i := 0; i < int(root.NamedChildCount()); i++ {
		c := root.NamedChild(i)
		if c == nil || c.Type() != "import_declaration" {
			continue
		}
		for j := 0; j < int(c.NamedChildCount()); j++ {
			id := c.NamedChild(j)
			if id == nil {
				continue
			}
			if id.Type() == "scoped_identifier" {
				fullPath := strings.TrimSpace(id.Content(src))
				parts := strings.Split(fullPath, ".")
				if len(parts) > 0 {
					simpleName := parts[len(parts)-1]
					if simpleName != "*" {
						imports[simpleName] = fullPath
					}
				}
			}
		}
	}
	return imports
}

func (h *JavaHandler) emitAnonymousClass(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	def := m.Captures["anon.def"]
	if def == nil || def.Node == nil {
		return
	}
	baseType := inferTypeFromJavaNewExpr(def.Node, src)
	if baseType == "" {
		return
	}
	line := def.StartLine + 1
	name := fmt.Sprintf("%s$anon@%d", baseType, line)
	idNode := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindType,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}
	id := basetypes.ToNodeIDWithContext(idNode, em.Context)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	nodeAuto397 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: line, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: map[string]any{basetypes.MetaAnonymous: true, basetypes.MetaScopeParent: baseType}, ArgCount: nil})
	em.Result.AddNode(nodeAuto397)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto397.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: line}))
	id = nodeAuto397.ID
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: id, To: basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: baseType, IsResolved: false}, Kind: basetypes.EdgeExtends, Line: line}))
}
