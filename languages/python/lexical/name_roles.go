package lexical

import sitter "github.com/winezer0/parser/tsitter"

// directiveNameRole distinguishes symbol uses from attribute names and keyword labels.
func directiveNameRole(node *sitter.Node) bool {
	parent := node.Parent()
	if parent == nil {
		return true
	}
	if parent.Type() == "keyword_pattern" && parent.NamedChildCount() > 0 && parent.NamedChild(0).Equal(node) {
		return false
	}
	for _, role := range []struct{ kind, field string }{
		{"attribute", "attribute"}, {"keyword_argument", "name"}, {"keyword_pattern", "key"},
	} {
		if parent.Type() == role.kind {
			field := parent.ChildByFieldName(role.field)
			if field != nil && field.Equal(node) {
				return false
			}
		}
	}
	if parent.Type() == "aliased_import" {
		alias := parent.ChildByFieldName("alias")
		return alias != nil && alias.Equal(node)
	}
	if parent.Type() == "dotted_name" {
		return directiveDottedRole(node, parent)
	}
	return true
}

// directiveDottedRole limits import/value paths to identifiers that bind or read a name.
func directiveDottedRole(node, dotted *sitter.Node) bool {
	parent := dotted.Parent()
	if parent != nil && parent.Type() == "aliased_import" {
		return false
	}
	if parent != nil && parent.Type() == "import_from_statement" {
		module := parent.ChildByFieldName("module_name")
		if module != nil && module.Equal(dotted) {
			return false
		}
	}
	return dotted.NamedChildCount() > 0 && dotted.NamedChild(0).Equal(node)
}

// directiveHeader visits only definition expressions evaluated in the enclosing block.
func (b *builder) directiveHeader(node *sitter.Node, visit func(*sitter.Node)) {
	if node.Type() != "function_definition" && node.Type() != "class_definition" && node.Type() != "lambda" {
		first := true
		children(node, func(child *sitter.Node) {
			if first && child.Type() == "for_in_clause" {
				visit(child.ChildByFieldName("right"))
				first = false
			}
		})
		outerWalrus(node, visit)
		return
	}
	children(node, func(child *sitter.Node) {
		if child.Type() == "parameters" || child.Type() == "lambda_parameters" {
			children(child, func(param *sitter.Node) {
				visit(param.ChildByFieldName("value"))
			})
			return
		}
		if child.Type() != "block" && child.Type() != "identifier" {
			visit(child)
		}
	})
}
