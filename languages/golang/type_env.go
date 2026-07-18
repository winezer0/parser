package golang

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// typeEnv 映射变量名到推断的类型名，在文件级别维护
type typeEnv map[string]string

// normalizeGoTypeName 规范化 Go 类型名称
// "*pkg.Foo" → "Foo", "[]*Foo" → "Foo", "map[K]V" → ""
func normalizeGoTypeName(t string) string {
	t = strings.TrimSpace(t)
	// 去除数组/切片前缀
	t = strings.TrimPrefix(t, "[]")
	if strings.HasPrefix(t, "[") {
		if end := strings.Index(t, "]"); end >= 0 {
			t = t[end+1:]
		}
	}
	// 跳过 map/chan/func 类型
	if strings.HasPrefix(t, "map[") || strings.HasPrefix(t, "chan ") || strings.HasPrefix(t, "func(") {
		return ""
	}
	// 去除指针前缀
	t = strings.TrimPrefix(t, "*")
	// 保留包限定名的最后一段
	if i := strings.LastIndex(t, "."); i >= 0 {
		t = t[i+1:]
	}
	// 去除泛型参数
	if i := strings.Index(t, "["); i >= 0 {
		t = t[:i]
	}
	// 跳过 Go 基本类型
	switch t {
	case "string", "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64", "complex64", "complex128",
		"bool", "byte", "rune", "error", "any":
		return ""
	}
	if t == "" {
		return ""
	}
	return t
}

// inferTypeFromGoExpr 从短变量声明的 RHS 推断类型
// 支持复合字面量、指针复合字面量、限定复合字面量和构造函数惯例
func inferTypeFromGoExpr(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "expression_list":
		if node.NamedChildCount() == 1 {
			return inferTypeFromGoExpr(node.NamedChild(0), src)
		}
	case "composite_literal":
		return compositeLiteralType(node, src)
	case "unary_expression":
		// &Foo{...} — 操作符是 "&"（第一个子节点），操作数是复合字面量
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() == "composite_literal" {
				return compositeLiteralType(c, src)
			}
		}
	case "call_expression":
		// 构造函数惯例：NewFoo(...) → Foo
		fn := node.ChildByFieldName("function")
		if fn == nil {
			return ""
		}
		var callName string
		switch fn.Type() {
		case "identifier":
			callName = fn.Content(src)
		case "selector_expression":
			field := fn.ChildByFieldName("field")
			if field != nil {
				callName = field.Content(src)
			}
		}
		if strings.HasPrefix(callName, "New") && len(callName) > 3 {
			return callName[3:]
		}
	}
	return ""
}

// compositeLiteralType 返回复合字面量的类型名称
func compositeLiteralType(lit *sitter.Node, src []byte) string {
	t := lit.ChildByFieldName("type")
	if t == nil {
		return ""
	}
	switch t.Type() {
	case "type_identifier":
		return t.Content(src)
	case "qualified_type":
		nameNode := t.ChildByFieldName("name")
		if nameNode != nil {
			return nameNode.Content(src)
		}
	case "pointer_type":
		for i := 0; i < int(t.NamedChildCount()); i++ {
			c := t.NamedChild(i)
			if c != nil && c.Type() == "type_identifier" {
				return c.Content(src)
			}
		}
	}
	return ""
}
