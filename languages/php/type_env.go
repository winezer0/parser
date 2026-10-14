package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type phpTypeBinding struct {
	name     string
	typeName string
	endByte  uint32
	origin   *sitter.Node
}

type phpTypeScope struct {
	startByte uint32
	endByte   uint32
	parent    int
	captures  map[string]bool
	bindings  []phpTypeBinding
}

type phpTypeEnv struct {
	scopes     []phpTypeScope
	properties []phpPropertyScope
}

func phpTypeEnvForContext(ctx *basetypes.HandlerCtx, root *sitter.Node, src []byte) *phpTypeEnv {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[phpHandlerContext](ctx, phpCtxKey); ok && hc != nil {
			if hc.typeEnv == nil {
				hc.typeEnv = phpBuildTypeEnv(root, src)
			}
			return hc.typeEnv
		}
	}
	return phpBuildTypeEnv(root, src)
}

// phpBuildTypeEnv builds type bindings separately for each PHP lexical function scope.
func phpBuildTypeEnv(root *sitter.Node, src []byte) *phpTypeEnv {
	if root == nil {
		return nil
	}
	env := &phpTypeEnv{scopes: []phpTypeScope{{startByte: root.StartByte(), endByte: root.EndByte(), parent: -1}}}
	phpWalkTypeEnv(root, src, 0, env)
	phpCollectPropertyScopes(root, src, env)
	return env
}

func phpWalkTypeEnv(node *sitter.Node, src []byte, scopeIndex int, env *phpTypeEnv) {
	if node == nil || env == nil {
		return
	}
	if scopeIndex == 0 && phpIsTypeScope(node) {
		scopeIndex = phpAddTypeScope(env, node, 0, src)
	}
	if phpIsParameterNode(node) {
		phpAddParamBinding(node, src, &env.scopes[scopeIndex])
	}
	if node.Type() == "assignment_expression" {
		phpAddAssignmentBinding(node, src, &env.scopes[scopeIndex])
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		phpSeedExceptionalArmUnknown(node, child, scopeIndex, env)
		phpSeedSwitchFallthroughUnknown(node, i, child, scopeIndex, env)
		phpSeedSwitchEarlierLabelUnknown(node, i, child, scopeIndex, env)
		phpSeedMatchConditionUnknown(node, i, child, scopeIndex, env)
		childScope := scopeIndex
		if child != nil && phpIsTypeScope(child) {
			childScope = phpAddTypeScope(env, child, scopeIndex, src)
		}
		phpWalkTypeEnv(child, src, childScope, env)
	}
	phpSeedSwitchLabelBodyUnknown(node, scopeIndex, env)
	phpSeedSwitchDefaultUnknown(node, scopeIndex, env)
	phpSeedMatchDefaultUnknown(node, scopeIndex, env)
	phpJoinTypeControl(node, scopeIndex, env)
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

// phpAddTypeScope records the immediate enclosing lexical scope and explicit captures.
func phpAddTypeScope(env *phpTypeEnv, node *sitter.Node, parent int, src []byte) int {
	scope := phpTypeScope{startByte: node.StartByte(), endByte: node.EndByte(), parent: parent}
	names := phpClosureValueUseNames(node, src)
	if node.Type() == "arrow_function" {
		names = phpArrowCaptureNames(node, src)
	}
	if len(names) > 0 {
		scope.captures = make(map[string]bool, len(names))
		for _, name := range names {
			scope.captures["$"+strings.TrimPrefix(name, "$")] = true
		}
	}
	env.scopes = append(env.scopes, scope)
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
		name: "$" + name, typeName: typeName, endByte: scope.startByte,
	})
}

// phpAddAssignmentBinding records the latest complete assignment, including unknown types.
func phpAddAssignmentBinding(node *sitter.Node, src []byte, scope *phpTypeScope) {
	if node == nil || scope == nil {
		return
	}
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	varName := extractPHPNewVarName(left, src)
	if varName == "" {
		return
	}
	className := ""
	if right.Type() == "object_creation_expression" {
		className = extractPHPNewClassName(right, src)
	}
	scope.bindings = append(scope.bindings, phpTypeBinding{
		name: varName, typeName: className, endByte: node.EndByte(), origin: node,
	})
}

// lookupAt returns type evidence visible at an exact PHP AST occurrence.
func (env *phpTypeEnv) lookupAt(name string, site *sitter.Node) string {
	if env == nil || site == nil || name == "" {
		return ""
	}
	selected := -1
	for i := range env.scopes {
		scope := &env.scopes[i]
		if scope.startByte > site.StartByte() || scope.endByte < site.EndByte() {
			continue
		}
		if selected < 0 || scope.endByte-scope.startByte < env.scopes[selected].endByte-env.scopes[selected].startByte {
			selected = i
		}
	}
	if selected < 0 {
		return ""
	}
	return env.lookupInScope(name, selected, site.StartByte(), site)
}

// lookupInScope resolves local bindings before consulting an explicit capture.
func (env *phpTypeEnv) lookupInScope(name string, scopeIndex int, before uint32, site *sitter.Node) string {
	scope := &env.scopes[scopeIndex]
	bestByte := uint32(0)
	result := ""
	found := false
	for _, binding := range scope.bindings {
		if binding.name != name || binding.endByte > before || binding.endByte < bestByte || !phpTypeBindingVisibleAt(binding.origin, site) {
			continue
		}
		bestByte, result, found = binding.endByte, binding.typeName, true
	}
	if found || !scope.captures[name] || scope.parent < 0 {
		return result
	}
	return env.lookupInScope(name, scope.parent, scope.startByte, site)
}

func phpNodeEndLine(node *sitter.Node) int {
	if node == nil {
		return 0
	}
	return int(node.EndPoint().Row) + 1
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
