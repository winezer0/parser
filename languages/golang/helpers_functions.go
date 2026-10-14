package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// goValueSelOwner resolves a selector to its containing AST function body.
func goValueSelOwner(value goDeferredValueSel, context goValueSelContext) string {
	if context.functionBodies != nil {
		for _, id := range context.functionBodies.Order {
			body := context.functionBodies.ByID[id].Body
			if body == nil || value.line < int(body.StartPoint().Row)+1 || value.line > int(body.EndPoint().Row)+1 {
				continue
			}
			startCol := basetypes.SourceColumnFromTreeSitterColumn(body.StartPoint().Column)
			endCol := basetypes.SourceColumnFromTreeSitterColumn(body.EndPoint().Column)
			if value.line == int(body.StartPoint().Row)+1 && value.col < startCol {
				continue
			}
			if value.line == int(body.EndPoint().Row)+1 && value.col >= endCol {
				continue
			}
			return id
		}
	}
	return context.funcRangeIndex.FindEnclosingFunc(value.line)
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

// findGoTypeNodeInAST Finds a type definition node with the specified name from the AST root node.
// In Go, type definitions are in type_declaration at the top level of source_file.
// Returns the node pointer, starting row (0 base), starting column (0 base), and node type (KindType/KindInterface).
// findGoTypeNodeInAST Finds a type definition node with the specified name from the AST root node.
// In Go, type definitions are in type_declaration at the top level of source_file.
// Returns the node pointer, starting row (0 base), starting column (0 base), and node type (KindType/KindInterface).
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
			return spec, int(spec.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(spec.StartPoint().Column), kind
		}
	}
	return nil, 0, 0, ""
}
