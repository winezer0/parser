package lexical

import sitter "github.com/winezer0/parser/tsitter"

// outerWalrus visits enclosing-block assignment targets without entering nested definitions.
func outerWalrus(node *sitter.Node, visit func(*sitter.Node)) {
	if node == nil {
		return
	}
	if node.Type() == "function_definition" || node.Type() == "lambda" || node.Type() == "class_definition" {
		return
	}
	if node.Type() == "named_expression" {
		visit(node.ChildByFieldName("name"))
	}
	children(node, func(child *sitter.Node) { outerWalrus(child, visit) })
}

// boundNames extracts assignment targets without treating attributes, keys, or types as locals.
func boundNames(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		return []*sitter.Node{node}
	case "attribute", "subscript", "type", "dotted_name", "string", "integer", "float", "none", "true", "false":
		return nil
	case "default_parameter", "typed_default_parameter":
		return boundNames(node.ChildByFieldName("name"))
	case "typed_parameter":
		var result []*sitter.Node
		children(node, func(child *sitter.Node) {
			if child.Type() == "identifier" || child.Type() == "list_splat_pattern" || child.Type() == "dictionary_splat_pattern" {
				result = append(result, boundNames(child)...)
			}
		})
		return result
	case "keyword_pattern":
		return patternNames(node)
	case "class_pattern":
		var result []*sitter.Node
		children(node, func(child *sitter.Node) {
			if child.Type() != "dotted_name" {
				result = append(result, patternNames(child)...)
			}
		})
		return result
	}
	var result []*sitter.Node
	children(node, func(child *sitter.Node) { result = append(result, boundNames(child)...) })
	return result
}

// patternNames excludes wildcard and qualified value patterns from match captures.
func patternNames(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "keyword_pattern" {
		if node.NamedChildCount() < 2 {
			return nil
		}
		return patternNames(node.NamedChild(int(node.NamedChildCount()) - 1))
	}
	if node.Type() == "dotted_name" {
		if node.NamedChildCount() == 1 {
			return boundNames(node.NamedChild(0))
		}
		return nil
	}
	if node.Type() == "class_pattern" {
		return boundNames(node)
	}
	if node.Type() == "dict_pattern" {
		var result []*sitter.Node
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child == nil || !child.IsNamed() || node.FieldNameForChild(i) == "key" {
				continue
			}
			result = append(result, patternNames(child)...)
		}
		return result
	}
	if node.Type() == "identifier" {
		return []*sitter.Node{node}
	}
	var result []*sitter.Node
	children(node, func(child *sitter.Node) { result = append(result, patternNames(child)...) })
	return result
}

// aliasNames isolates the runtime alias name from its generic type parameters.
func aliasNames(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "identifier" {
		return []*sitter.Node{node}
	}
	if node.NamedChildCount() > 0 {
		return aliasNames(node.NamedChild(0))
	}
	return nil
}
