package php

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

type phpTypeBinding struct {
	name     string
	typeName string
	line     int
}

type phpTypeScope struct {
	start    int
	end      int
	bindings []phpTypeBinding
}

type phpTypeEnv struct {
	scopes     []phpTypeScope
	properties []phpPropertyScope
}

// phpBuildTypeEnv builds type bindings separately for each PHP lexical function scope.
func phpBuildTypeEnv(root *sitter.Node, src []byte) *phpTypeEnv {
	if root == nil {
		return nil
	}
	env := &phpTypeEnv{scopes: []phpTypeScope{{start: 1, end: phpNodeEndLine(root)}}}
	phpWalkTypeEnv(root, src, 0, env)
	phpCollectPropertyScopes(root, src, env)
	return env
}

func phpWalkTypeEnv(node *sitter.Node, src []byte, scopeIndex int, env *phpTypeEnv) {
	if node == nil || env == nil {
		return
	}
	if scopeIndex == 0 && phpIsTypeScope(node) {
		scopeIndex = phpAddTypeScope(env, node)
	}
	if node.Type() == "simple_parameter" || node.Type() == "property_promotion_parameter" {
		phpAddParamBinding(node, src, &env.scopes[scopeIndex])
	}
	if node.Type() == "assignment_expression" {
		phpAddNewBinding(node, src, &env.scopes[scopeIndex])
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		childScope := scopeIndex
		if child != nil && phpIsTypeScope(child) {
			childScope = phpAddTypeScope(env, child)
		}
		phpWalkTypeEnv(child, src, childScope, env)
	}
}

func phpIsTypeScope(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "function_definition", "method_declaration", "anonymous_function", "arrow_function":
		return true
	default:
		return false
	}
}

func phpAddTypeScope(env *phpTypeEnv, node *sitter.Node) int {
	env.scopes = append(env.scopes, phpTypeScope{
		start: int(node.StartPoint().Row) + 1,
		end:   phpNodeEndLine(node),
	})
	return len(env.scopes) - 1
}

func phpAddParamBinding(node *sitter.Node, src []byte, scope *phpTypeScope) {
	if node == nil || scope == nil {
		return
	}
	nameNode := findPHPParamName(node)
	typeNode := node.ChildByFieldName("type")
	if nameNode == nil || typeNode == nil {
		return
	}
	name := strings.TrimPrefix(strings.TrimSpace(nameNode.Content(src)), "$")
	typeName := phpNormalizeClassName(typeNode.Content(src))
	if name == "" || typeName == "" {
		return
	}
	scope.bindings = append(scope.bindings, phpTypeBinding{
		name: "$" + name, typeName: typeName, line: scope.start,
	})
}

func phpAddNewBinding(node *sitter.Node, src []byte, scope *phpTypeScope) {
	if node == nil || scope == nil {
		return
	}
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil || right.Type() != "object_creation_expression" {
		return
	}
	varName := extractPHPNewVarName(left, src)
	className := extractPHPNewClassName(right, src)
	if varName == "" || className == "" {
		return
	}
	scope.bindings = append(scope.bindings, phpTypeBinding{
		name: varName, typeName: className, line: int(node.StartPoint().Row) + 1,
	})
}

func phpNodeEndLine(node *sitter.Node) int {
	if node == nil {
		return 0
	}
	return int(node.EndPoint().Row) + 1
}

// lookup returns the nearest preceding binding in the innermost containing scope.
func (env *phpTypeEnv) lookup(name string, line int) string {
	if env == nil || name == "" {
		return ""
	}
	var selected *phpTypeScope
	for i := range env.scopes {
		scope := &env.scopes[i]
		if line < scope.start || (scope.end > 0 && line > scope.end) {
			continue
		}
		if selected == nil || scope.start >= selected.start && scope.end <= selected.end {
			selected = scope
		}
	}
	if selected == nil {
		return ""
	}
	bestLine := -1
	result := ""
	ambiguous := false
	for _, binding := range selected.bindings {
		if binding.name != name || binding.line > line {
			continue
		}
		if binding.line > bestLine {
			bestLine, result, ambiguous = binding.line, binding.typeName, false
			continue
		}
		if binding.line == bestLine && binding.typeName != result {
			ambiguous = true
		}
	}
	if ambiguous {
		return ""
	}
	return result
}

func extractPHPNewVarName(left *sitter.Node, src []byte) string {
	if left == nil || (left.Type() != "variable" && left.Type() != "variable_name") {
		return ""
	}
	text := strings.TrimSpace(left.Content(src))
	if text == "" || text[0] != '$' {
		return ""
	}
	return text
}

func extractPHPNewClassName(right *sitter.Node, src []byte) string {
	if right == nil {
		return ""
	}
	for i := 0; i < int(right.NamedChildCount()); i++ {
		child := right.NamedChild(i)
		if child == nil || (child.Type() != "name" && child.Type() != "qualified_name") {
			continue
		}
		return phpNormalizeClassName(child.Content(src))
	}
	return ""
}

func phpNormalizeClassName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "?")
	if strings.ContainsAny(name, "|&") {
		return ""
	}
	name = strings.TrimPrefix(name, "\\")
	if idx := strings.LastIndex(name, "\\"); idx >= 0 {
		name = name[idx+1:]
	}
	return name
}
