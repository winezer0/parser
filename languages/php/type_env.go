package php

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

func phpBuildTypeEnv(root *sitter.Node, src []byte) map[string]string {
	if root == nil {
		return nil
	}
	tenv := make(map[string]string)
	walkPHPNewExpr(root, src, tenv)
	return tenv
}

func walkPHPNewExpr(node *sitter.Node, src []byte, tenv map[string]string) {
	if node == nil {
		return
	}

	if node.Type() == "assignment_expression" {
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		if left != nil && right != nil && right.Type() == "object_creation_expression" {
			varName := extractPHPNewVarName(left, src)
			className := extractPHPNewClassName(right, src)
			if varName != "" && className != "" {
				tenv[varName] = className
			}
		}
	}

	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkPHPNewExpr(node.NamedChild(i), src, tenv)
	}
}

func extractPHPNewVarName(left *sitter.Node, src []byte) string {
	t := left.Type()
	if t != "variable" && t != "variable_name" {
		return ""
	}
	text := strings.TrimSpace(left.Content(src))
	if text == "" || text[0] != '$' {
		return ""
	}
	return text
}

func extractPHPNewClassName(right *sitter.Node, src []byte) string {
	for i := 0; i < int(right.NamedChildCount()); i++ {
		child := right.NamedChild(i)
		if child == nil {
			continue
		}
		t := child.Type()
		if t != "name" && t != "qualified_name" {
			continue
		}
		return phpNormalizeClassName(child.Content(src))
	}
	return ""
}

func phpNormalizeClassName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "\\")
	if idx := strings.LastIndex(name, "\\"); idx >= 0 {
		name = name[idx+1:]
	}
	return name
}
