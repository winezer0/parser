package python

import sitter "github.com/winezer0/parser/tsitter"

// pyDecoratorHandlerName returns the function name declared by a Python decorator.
func pyDecoratorHandlerName(decorator *sitter.Node, src []byte) string {
	for current := decorator.Parent(); current != nil; current = current.Parent() {
		if current.Type() != "decorated_definition" {
			continue
		}
		for i := 0; i < int(current.NamedChildCount()); i++ {
			child := current.NamedChild(i)
			if child == nil || (child.Type() != "function_definition" && child.Type() != "async_function_definition") {
				continue
			}
			name := child.ChildByFieldName("name")
			if name != nil {
				return name.Content(src)
			}
		}
		return ""
	}
	return ""
}
