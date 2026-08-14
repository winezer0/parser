package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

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

// importPathValues ​​extracts all path values ​​from alias → path map
func importPathValues(imports map[string]string) []string {
	var paths []string
	for _, p := range imports {
		paths = append(paths, p)
	}
	return paths
}

// disambiguateIDSimple Simple ID deduplication version
func disambiguateIDSimple(seen map[string]bool, baseID string, _ int) (string, bool) {
	if !seen[baseID] {
		seen[baseID] = true
		return baseID, true
	}
	return "", false
}

// goParamNodeID returns the canonical ID of the Go parameter node
func goParamNodeID(name string, _ int, filePath string, line int) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: filePath, StartLine: line, IsResolved: false},
		nil,
	)
}

// goFuncBodyForNode finds the function body from the AST root node
func goFuncBodyForNode(node *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	if root == nil || node == nil {
		return nil
	}
	// Find the corresponding function/method declaration in the AST based on the starting line of the node
	var result *sitter.Node
	var walkFn func(n *sitter.Node)
	walkFn = func(n *sitter.Node) {
		if n == nil || result != nil {
			return
		}
		switch n.Type() {
		case "function_declaration":
			if int(n.StartPoint().Row)+1 == node.StartLine {
				result = n.ChildByFieldName("body")
			}
		case "method_declaration":
			if int(n.StartPoint().Row)+1 == node.StartLine {
				result = n.ChildByFieldName("body")
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walkFn(n.NamedChild(i))
		}
	}
	walkFn(root)
	return result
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
			return spec, int(spec.StartPoint().Row), int(spec.StartPoint().Column), kind
		}
	}
	return nil, 0, 0, ""
}
