package javascript

import (
	sitter "github.com/winezer0/parser/tsitter"
)

// jsBuildTypeEnv 从 new 表达式构建全局变量→类型映射
// 返回 map[varName]typeName
func jsBuildTypeEnv(root *sitter.Node, src []byte) map[string]string {
	if root == nil {
		return nil
	}
	tenv := make(map[string]string)
	walkJSNewExpr(root, src, tenv)
	return tenv
}

// walkJSNewExpr 遍历 new 表达式，收集 varName → TypeName
func walkJSNewExpr(node *sitter.Node, src []byte, tenv map[string]string) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "lexical_declaration", "variable_declaration":
		for index := 0; index < int(node.NamedChildCount()); index++ {
			decl := node.NamedChild(index)
			if decl == nil || decl.Type() != "variable_declarator" {
				continue
			}
			nameNode := decl.ChildByFieldName("name")
			valueNode := decl.ChildByFieldName("value")
			if nameNode == nil || valueNode == nil {
				continue
			}
			if valueNode.Type() != "new_expression" {
				continue
			}
			ctor := valueNode.ChildByFieldName("constructor")
			if ctor == nil {
				continue
			}
			varName := nameNode.Content(src)
			typeName := ctor.Content(src)
			if varName != "" && typeName != "" {
				tenv[varName] = typeName
			}
		}
	}

	for index := 0; index < int(node.NamedChildCount()); index++ {
		walkJSNewExpr(node.NamedChild(index), src, tenv)
	}
}
