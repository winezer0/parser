package typescript

import (
	"github.com/winezer0/parser/basetypes"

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
	return tsRouteObjectField(objNode, src, name)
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
		return tsStaticStringArg(v, src)
	}
	return ""
}

// injectDecoratorArg gets the argument of @Inject decorator
func injectDecoratorArg(dec *sitter.Node, src []byte, decoratorName string) string {
	call := nestDecoratorCall(dec)
	if call == nil {
		return ""
	}
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Type() != "identifier" || fn.Content(src) != decoratorName {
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
			return tsStaticStringArg(arg, src)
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
func injectInitializerType(field *sitter.Node, src []byte, result *basetypes.ExtractionResult) string {
	value := field.ChildByFieldName("value")
	if value == nil || value.Type() != "call_expression" {
		return ""
	}
	fn := value.ChildByFieldName("function")
	if fn == nil || fn.Type() != "identifier" || fn.Content(src) != "inject" {
		return ""
	}
	binding, imported := tsImportBindingFor(result, "inject")
	if !imported || binding.ImportPath != "@angular/core" || binding.ImportedName != "inject" || !tsImportVisibleAtCall(value, "inject", src) {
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

// tsClassFieldReceiverType uses the enclosing class declaration for this.field calls.
func tsClassFieldReceiverType(call *sitter.Node, fieldName string, src []byte, result *basetypes.ExtractionResult) (string, bool) {
	if call == nil {
		return "", false
	}
	for class := call.Parent(); class != nil; class = class.Parent() {
		if class.Type() != "class_declaration" && class.Type() != "class" {
			continue
		}
		staticContext, memberFound := false, false
		for enclosing := call.Parent(); enclosing != nil && !enclosing.Equal(class); enclosing = enclosing.Parent() {
			if enclosing.Type() == "method_definition" || enclosing.Type() == "public_field_definition" {
				staticContext, memberFound = tsIsStaticMember(enclosing, src), true
				break
			}
		}
		if !memberFound {
			return "", true
		}
		body := class.ChildByFieldName("body")
		if body == nil {
			return "", true
		}
		for i := 0; i < int(body.NamedChildCount()); i++ {
			member := body.NamedChild(i)
			if member == nil {
				continue
			}
			if member.Type() == "public_field_definition" && classFieldName(member, src) == fieldName {
				if tsIsStaticMember(member, src) != staticContext {
					continue
				}
				if typeName := classFieldTypeAnnotation(member, src); typeName != "" {
					return typeName, true
				}
				if typeName := tsConstructorTypeName(member.ChildByFieldName("value"), src); typeName != "" {
					return typeName, true
				}
				return injectInitializerType(member, src, result), true
			}
			if staticContext || member.Type() != "method_definition" {
				continue
			}
			name := member.ChildByFieldName("name")
			if name == nil || name.Content(src) != "constructor" {
				continue
			}
			params := member.ChildByFieldName("parameters")
			if params == nil {
				continue
			}
			for j := 0; j < int(params.NamedChildCount()); j++ {
				param := params.NamedChild(j)
				if param != nil && hasParameterPropertyModifier(param) && tsParamName(param, src) == fieldName {
					return normalizeTypeName(tsParamTypeRaw(param, src)), true
				}
			}
		}
		return "", true
	}
	return "", false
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

// tsNestDecoratorImported requires a visible decorator import from the expected provider.
func tsNestDecoratorImported(decorator *sitter.Node, importedName, module string, src []byte, result *basetypes.ExtractionResult) bool {
	if decorator == nil || result == nil {
		return false
	}
	fn := decorator.NamedChild(0)
	if call := nestDecoratorCall(decorator); call != nil {
		fn = call.ChildByFieldName("function")
	}
	if fn == nil || fn.Type() != "identifier" {
		return false
	}
	localName := fn.Content(src)
	binding, ok := tsImportBindingFor(result, localName)
	return ok && binding.ImportPath == module && binding.ImportedName == importedName && tsImportVisibleAtCall(fn, localName, src)
}
