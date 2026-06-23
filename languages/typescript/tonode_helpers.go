package typescript

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// tsTypeParams 读取声明节点的 type_parameters 子节点，
// 返回每个泛型参数的 {name, bound, default} 映射
func tsTypeParams(decl *sitter.Node, src []byte) []map[string]string {
	if decl == nil {
		return nil
	}
	tps := decl.ChildByFieldName("type_parameters")
	if tps == nil {
		return nil
	}
	var out []map[string]string
	for i := 0; i < int(tps.NamedChildCount()); i++ {
		tp := tps.NamedChild(i)
		if tp == nil || tp.Type() != "type_parameter" {
			continue
		}
		entry := map[string]string{}
		if n := tp.ChildByFieldName("name"); n != nil {
			entry["name"] = n.Content(src)
		}
		for j := 0; j < int(tp.ChildCount()); j++ {
			c := tp.Child(j)
			if c == nil {
				continue
			}
			switch c.Type() {
			case "constraint":
				txt := strings.TrimSpace(c.Content(src))
				txt = strings.TrimPrefix(txt, "extends")
				entry["bound"] = strings.TrimSpace(txt)
			case "default_type":
				txt := strings.TrimSpace(c.Content(src))
				txt = strings.TrimPrefix(txt, "=")
				entry["default"] = strings.TrimSpace(txt)
			}
		}
		if entry["name"] != "" {
			out = append(out, entry)
		}
	}
	return out
}

// tsParamsList 返回函数/方法/箭头节点的参数列表子节点
func tsParamsList(decl *sitter.Node) *sitter.Node {
	if decl == nil {
		return nil
	}
	if p := decl.ChildByFieldName("parameters"); p != nil {
		return p
	}
	for i := 0; i < int(decl.ChildCount()); i++ {
		c := decl.Child(i)
		if c != nil && (c.Type() == "formal_parameters" || c.Type() == "call_signature") {
			return c
		}
	}
	return nil
}

// tsReturnTypeRaw 返回函数/方法的返回类型原始文本（不含规范化）
func tsReturnTypeRaw(decl *sitter.Node, src []byte) string {
	if decl == nil {
		return ""
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c == nil || c.Type() != "type_annotation" {
			continue
		}
		if c.NamedChildCount() > 0 {
			tn := c.NamedChild(0)
			if tn != nil {
				return strings.TrimSpace(tn.Content(src))
			}
		}
	}
	return ""
}

// tsParamTypeRaw 返回参数的类型注解原始文本
func tsParamTypeRaw(p *sitter.Node, src []byte) string {
	if p == nil {
		return ""
	}
	ta := p.ChildByFieldName("type")
	if ta == nil {
		for i := 0; i < int(p.NamedChildCount()); i++ {
			c := p.NamedChild(i)
			if c != nil && c.Type() == "type_annotation" {
				ta = c
				break
			}
		}
	}
	if ta == nil {
		return ""
	}
	for i := 0; i < int(ta.NamedChildCount()); i++ {
		c := ta.NamedChild(i)
		if c == nil {
			continue
		}
		return strings.TrimSpace(c.Content(src))
	}
	return ""
}

// canonicalizeTSTypeRef 规范化 TS 类型引用，剥离泛型包装和修饰符
func canonicalizeTSTypeRef(t string) string {
	t = strings.TrimSpace(t)
	if t == "" {
		return ""
	}
	t = strings.TrimPrefix(t, ":")
	t = strings.TrimSpace(t)
	t = strings.TrimPrefix(t, "readonly ")
	for _, wrapper := range []string{"Promise", "Array", "ReadonlyArray", "Awaited"} {
		if strings.HasPrefix(t, wrapper+"<") && strings.HasSuffix(t, ">") {
			inner := t[len(wrapper)+1 : len(t)-1]
			return canonicalizeTSTypeRef(inner)
		}
	}
	for strings.HasSuffix(t, "[]") {
		t = strings.TrimSuffix(t, "[]")
		t = strings.TrimSpace(t)
	}
	for strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") {
		t = strings.TrimSpace(t[1 : len(t)-1])
	}
	return t
}

// maxTSUnionMembers 限制联合类型拆分最大分支数
const maxTSUnionMembers = 16

// splitTSUnionType 在顶层 | 和 & 边界处拆分 TS 类型字符串
func splitTSUnionType(t string) []string {
	t = strings.TrimSpace(t)
	if t == "" {
		return nil
	}
	t = strings.TrimPrefix(t, ":")
	t = strings.TrimSpace(t)
	depth := 0
	parts := []string{}
	cur := strings.Builder{}
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			parts = append(parts, s)
		}
		cur.Reset()
	}
	for i := 0; i < len(t); i++ {
		c := t[i]
		switch c {
		case '<', '(', '{', '[':
			depth++
		case '>', ')', '}', ']':
			if depth > 0 {
				depth--
			}
		case '|', '&':
			if depth == 0 {
				flush()
				if len(parts) > maxTSUnionMembers {
					return nil
				}
				continue
			}
		}
		cur.WriteByte(c)
	}
	flush()
	if len(parts) > maxTSUnionMembers {
		return nil
	}
	return parts
}

// isTSPrimitive 检查类型名是否为 TS 内置基本类型
func isTSPrimitive(t string) bool {
	switch t {
	case "", "void", "any", "unknown", "never", "null", "undefined",
		"string", "number", "boolean", "bigint", "symbol", "object",
		"this", "true", "false":
		return true
	}
	return false
}

// tsCallableNode 提取可调用的函数形体节点（含 parameters 字段）
func tsCallableNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.ChildByFieldName("parameters") != nil {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if found := tsCallableNode(child); found != nil {
			return found
		}
	}
	return node
}
