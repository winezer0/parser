package golang

import (
	"strings"

	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// goValueSelOwner resolves a selector to its containing AST function body.
func goValueSelOwner(value goDeferredValueSel, context goValueSelContext) string {
	if value.node != nil {
		return goCallableOwner(value.node, context.functionBodies)
	}
	if context.funcRangeIndex != nil {
		return context.funcRangeIndex.FindEnclosingFunc(value.line)
	}
	return ""
}

// resolveGoValueReceiverChain resolves a selector path after seeding its base from the enclosing callable parameters.
func resolveGoValueReceiverChain(expression, callerID string, context goValueSelContext) (goChainType, bool) {
	if chain, ok := resolveGoStdlibChainType(expression, context.tenv, context.imports); ok {
		return chain, true
	}
	base := strings.SplitN(expression, ".", 2)[0]
	declared := resolveReceiverTypeWithParams(base, context.tenv, context.paramsByFunc, callerID)
	if declared == "" {
		return goChainType{}, false
	}
	env := make(typeEnv, len(context.tenv)+1)
	for name, typeName := range context.tenv {
		env[name] = typeName
	}
	env[base] = declared
	return resolveGoStdlibChainType(expression, env, context.imports)
}

// isGoroutineSpawn checks whether the calling expression is a goroutine startup
func isGoroutineSpawn(callNode *sitter.Node) bool {
	if callNode == nil {
		return false
	}
	parent := callNode.Parent()
	if parent == nil {
		return false
	}
	// go_statement contains the calling expression
	return parent.Type() == "go_statement"
}

// buildFuncSignature builds the function signature string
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

// stripNewlines removes newlines from a string and compresses whitespace
func stripNewlines(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.TrimSpace(s)
}

// indexGoFunctionBodies indexes Go function and method bodies by their start line.
func indexGoFunctionBodies(root *sitter.Node) map[int]*sitter.Node {
	index := make(map[int]*sitter.Node)
	if root == nil {
		return index
	}
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		switch node.Type() {
		case "function_declaration", "method_declaration":
			line := int(node.StartPoint().Row) + 1
			if _, exists := index[line]; !exists {
				index[line] = node.ChildByFieldName("body")
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
	return index
}
