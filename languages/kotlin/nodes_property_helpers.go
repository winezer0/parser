package kotlin

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

func kotlinPropertyIsConst(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	text := node.Content(src)
	return strings.Contains(text, "const val ")
}

func kotlinPropertyType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	idx := strings.Index(text, ":")
	if idx < 0 {
		return ""
	}
	tail := strings.TrimSpace(text[idx+1:])
	for _, sep := range []string{"=", " by ", "{", "\n"} {
		if end := strings.Index(tail, sep); end >= 0 {
			tail = tail[:end]
		}
	}
	return strings.TrimSpace(tail)
}

// isInsideClassBody 检查 function_declaration 节点是否嵌套在 class_body 内部。
// class_body 内部的方法由 emitMethod 以 KindMethod 发射，此函数防止 emitFunction 发射重复的 KindFunction 节点。
// 与 Rust 的 isInsideImpl 同模式：向上遍历父节点，遇 class_body 返回 true；
// 遇到另一个 function_declaration（嵌套本地函数）或 source_file 则停止并返回 false。
func isInsideClassBody(node *sitter.Node) bool {
	for p := node.Parent(); p != nil; p = p.Parent() {
		switch p.Type() {
		case "class_body":
			return true
		case "function_declaration":
			// 嵌套本地函数 — 停止，不是类方法
			return false
		case "source_file":
			return false
		}
	}
	return false
}

// kotlinConstLiteralValue 从 Kotlin const val 声明中提取字符串或数字字面量值
func kotlinConstLiteralValue(decl *sitter.Node, src []byte) (string, bool) {
	if decl == nil {
		return "", false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		child := decl.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "variable_declaration", "modifiers", "binding_pattern_kind", "type_parameters", "getter", "setter", "type_constraints":
			continue
		}
		// 跳过等号（非命名节点），取第一个表达式子节点
		switch child.Type() {
		case "string_literal":
			return child.Content(src), true
		case "integer_literal":
			return child.Content(src), true
		case "real_literal":
			return child.Content(src), true
		case "boolean_literal":
			return child.Content(src), true
		case "character_literal":
			return child.Content(src), true
		}
	}
	return "", false
}
