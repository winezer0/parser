package typescript

import (
	sitter "github.com/winezer0/parser/tsitter"
)

// --- NestJS DI helper functions ---

// methodIsStatic determines if a method is static
func methodIsStatic(m *sitter.Node) bool {
	for i := 0; i < int(m.ChildCount()); i++ {
		c := m.Child(i)
		if c != nil && c.Type() == "static" {
			return true
		}
	}
	return false
}

// objectFieldValue gets the value of an object field
func objectFieldValue(objNode *sitter.Node, src []byte, name string) *sitter.Node {
	for i := 0; i < int(objNode.NamedChildCount()); i++ {
		p := objNode.NamedChild(i)
		if p == nil || p.Type() != "pair" {
			continue
		}
		key := p.ChildByFieldName("key")
		if key == nil {
			continue
		}
		if key.Content(src) != name {
			continue
		}
		return p.ChildByFieldName("value")
	}
	return nil
}

// objectFieldIdentifier gets the identifier of an object field
func objectFieldIdentifier(objNode *sitter.Node, src []byte, name string) string {
	v := objectFieldValue(objNode, src, name)
	if v == nil || v.Type() != "identifier" {
		return ""
	}
	return v.Content(src)
}

// objectFieldToken gets the token of an object field
func objectFieldToken(objNode *sitter.Node, src []byte, name string) string {
	v := objectFieldValue(objNode, src, name)
	if v == nil {
		return ""
	}
	switch v.Type() {
	case "identifier":
		return v.Content(src)
	case "string":
		s := v.Content(src)
		if len(s) >= 2 {
			return s[1 : len(s)-1]
		}
	}
	return ""
}

// injectDecoratorArg gets the argument of @Inject decorator
func injectDecoratorArg(dec *sitter.Node, src []byte) string {
	call := nestDecoratorCall(dec)
	if call == nil {
		return ""
	}
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Type() != "identifier" || fn.Content(src) != "Inject" {
		return ""
	}
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return ""
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		switch arg.Type() {
		case "identifier":
			return arg.Content(src)
		case "string":
			s := arg.Content(src)
			if len(s) >= 2 {
				return s[1 : len(s)-1]
			}
		}
	}
	return ""
}

// classFieldName gets the class field name
func classFieldName(field *sitter.Node, src []byte) string {
	nameNode := field.ChildByFieldName("name")
	if nameNode == nil || nameNode.Type() != "property_identifier" {
		return ""
	}
	return nameNode.Content(src)
}

// classFieldTypeAnnotation gets the class field type annotation
func classFieldTypeAnnotation(field *sitter.Node, src []byte) string {
	for i := 0; i < int(field.NamedChildCount()); i++ {
		c := field.NamedChild(i)
		if c == nil || c.Type() != "type_annotation" {
			continue
		}
		for j := 0; j < int(c.NamedChildCount()); j++ {
			tn := c.NamedChild(j)
			if tn == nil {
				continue
			}
			return normalizeTypeName(tn.Content(src))
		}
	}
	return ""
}

// injectInitializerType gets the inject() initializer type
func injectInitializerType(field *sitter.Node, src []byte) string {
	value := field.ChildByFieldName("value")
	if value == nil || value.Type() != "call_expression" {
		return ""
	}
	fn := value.ChildByFieldName("function")
	if fn == nil || fn.Type() != "identifier" || fn.Content(src) != "inject" {
		return ""
	}
	args := value.ChildByFieldName("arguments")
	if args == nil {
		return ""
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		if arg.Type() == "identifier" {
			return arg.Content(src)
		}
		return ""
	}
	return ""
}

// hasParameterPropertyModifier checks if a parameter has a property modifier
func hasParameterPropertyModifier(p *sitter.Node) bool {
	for i := 0; i < int(p.ChildCount()); i++ {
		c := p.Child(i)
		if c == nil {
			continue
		}
		switch c.Type() {
		case "accessibility_modifier", "readonly":
			return true
		case "override_modifier":
			// override can be accompanied by visibility modifiers, continue scanning
		}
	}
	return false
}

// paramIdentifier gets the parameter identifier
func paramIdentifier(p *sitter.Node, src []byte) string {
	pattern := p.ChildByFieldName("pattern")
	if pattern != nil && pattern.Type() == "identifier" {
		return pattern.Content(src)
	}
	for i := 0; i < int(p.NamedChildCount()); i++ {
		c := p.NamedChild(i)
		if c != nil && c.Type() == "identifier" {
			return c.Content(src)
		}
	}
	return ""
}

// paramTypeAnnotation gets the parameter type annotation
func paramTypeAnnotation(p *sitter.Node, src []byte) string {
	ta := p.ChildByFieldName("type")
	if ta == nil {
		for i := 0; i < int(p.NamedChildCount()); i++ {
			c := p.NamedChild(i)
			if c != nil && c.Type() == "type_annotation" {
				ta = c
				break
			}
		}
	}
	if ta == nil {
		return ""
	}
	for i := 0; i < int(ta.NamedChildCount()); i++ {
		c := ta.NamedChild(i)
		if c == nil {
			continue
		}
		return normalizeTypeName(c.Content(src))
	}
	return ""
}

// walkNodes traverses AST nodes
func walkNodes(node *sitter.Node, visit func(*sitter.Node)) {
	if node == nil {
		return
	}
	visit(node)
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkNodes(node.NamedChild(i), visit)
	}
}
