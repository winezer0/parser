package java

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaTypeExpression preserves bounded receiver syntax and the authoritative lexical selection.
func javaTypeExpression(node *sitter.Node, src []byte, result *basetypes.ExtractionResult, depth int) *basetypes.JavaTypeExpression {
	if node == nil || depth >= basetypes.JavaTypeContextMaxDepth {
		return nil
	}
	switch node.Type() {
	case "parenthesized_expression":
		return javaTypeExpression(node.NamedChild(0), src, result, depth+1)
	case "identifier":
		name := node.Content(src)
		lookup := javaLexicalLookup(result, node, name, basetypes.LexicalNamespaceValue)
		storage := lookup.State == basetypes.LexicalBound || (!lookup.Dynamic && lookup.Binding.Declaration.Line > 0 && lookup.Binding.TypeName != "")
		if !storage || lookup.Binding.Kind == basetypes.LexicalImport {
			return javaStaticTypeExpression(node, src, result)
		}
		expression := javaRawTypeExpression(lookup.Binding.TypeName, node, src, result)
		expression.Name, expression.Declaration = name, lookup.Binding.Declaration
		return expression
	case "this":
		return &basetypes.JavaTypeExpression{RawType: javaEnclosingReceiver(node, src)}
	case "object_creation_expression", "cast_expression":
		if typ := node.ChildByFieldName("type"); typ != nil {
			return javaRawTypeExpression(typ.Content(src), node, src, result)
		}
	case "field_access":
		receiver := javaTypeExpression(node.ChildByFieldName("object"), src, result, depth+1)
		field := node.ChildByFieldName("field")
		if receiver != nil && field != nil {
			return &basetypes.JavaTypeExpression{Receiver: receiver, Field: field.Content(src)}
		}
	case "method_invocation":
		name, args := node.ChildByFieldName("name"), node.ChildByFieldName("arguments")
		if name == nil || args == nil {
			return nil
		}
		receiver := javaTypeExpression(node.ChildByFieldName("object"), src, result, depth+1)
		if node.ChildByFieldName("object") == nil {
			receiver = &basetypes.JavaTypeExpression{RawType: javaEnclosingReceiver(node, src)}
		}
		if receiver != nil {
			return &basetypes.JavaTypeExpression{Receiver: receiver, Method: name.Content(src), ArgCount: int(args.NamedChildCount())}
		}
	}
	return nil
}

// javaStaticTypeExpression accepts a declared type or an unoccupied java.lang prelude name.
func javaStaticTypeExpression(node *sitter.Node, src []byte, result *basetypes.ExtractionResult) *basetypes.JavaTypeExpression {
	name := node.Content(src)
	if javaLexicalLookup(result, node, name, basetypes.LexicalNamespaceValue).State != basetypes.LexicalAbsent {
		return nil
	}
	typed := javaLexicalLookup(result, node, name, basetypes.LexicalNamespaceType)
	if typed.State == basetypes.LexicalBound {
		return javaRawTypeExpression(name, node, src, result)
	}
	if typed.State != basetypes.LexicalAbsent {
		return nil
	}
	if _, ok := stdlib.LookupType(basetypes.LanguageJava, "java.lang", name); ok {
		return javaRawTypeExpression("java.lang."+name, node, src, result)
	}
	return nil
}

// javaLambdaTypeContext records target syntax without selecting an overload or functional interface.
func javaLambdaTypeContext(node *sitter.Node, src []byte, result *basetypes.ExtractionResult) basetypes.JavaLambdaContext {
	child := node
	for child.Parent() != nil && child.Parent().Type() == "parenthesized_expression" {
		child = child.Parent()
	}
	parent := child.Parent()
	if parent == nil {
		return basetypes.JavaLambdaContext{}
	}
	switch parent.Type() {
	case "variable_declarator":
		if value := parent.ChildByFieldName("value"); value != nil && value.Equal(child) {
			if typ := parent.Parent().ChildByFieldName("type"); typ != nil {
				return basetypes.JavaLambdaContext{Target: javaRawTypeExpression(typ.Content(src), node, src, result)}
			}
		}
	case "cast_expression":
		return basetypes.JavaLambdaContext{Target: javaTypeExpression(parent, src, result, 0)}
	case "argument_list":
		call := parent.Parent()
		if call == nil || call.Type() != "method_invocation" {
			break
		}
		for i := 0; i < int(parent.NamedChildCount()); i++ {
			if parent.NamedChild(i).Equal(child) {
				return basetypes.JavaLambdaContext{Target: javaTypeExpression(call, src, result, 0), Argument: basetypes.ParameterIndexFromZeroBased(i)}
			}
		}
	}
	return basetypes.JavaLambdaContext{}
}

// stampJavaTypeContext encodes syntax as JSON to preserve it through existing metadata stores.
func stampJavaTypeContext(meta map[string]any, key string, value any) {
	if data, err := json.Marshal(value); err == nil {
		meta[key] = string(data)
	}
}

// stampJavaContextDeclarations preserves generic order and unabridged callable signatures.
func stampJavaContextDeclarations(em *tsemitter.NodeEmitter, src []byte) {
	byPosition := make(map[basetypes.LexicalPosition][]*basetypes.Node)
	for _, node := range em.Result.Nodes {
		at := basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}
		byPosition[at] = append(byPosition[at], node)
	}
	javasyntax.Walk(em.Root, func(ast *sitter.Node) bool {
		switch ast.Type() {
		case "class_declaration", "interface_declaration", "record_declaration", "method_declaration":
		default:
			return true
		}
		for _, node := range byPosition[javaSourcePosition(ast)] {
			if node.Kind != basetypes.KindMethod && node.Kind != basetypes.KindType && node.Kind != basetypes.KindInterface {
				continue
			}
			stampJavaContextDeclaration(node, ast, src)
		}
		return true
	})
}

// stampJavaContextDeclaration keeps generic names and parameter types in source order.
func stampJavaContextDeclaration(node *basetypes.Node, ast *sitter.Node, src []byte) {
	if node.Meta == nil {
		node.Meta = make(map[string]any)
	}
	if types := ast.ChildByFieldName("type_parameters"); types != nil {
		var names []string
		for i := 0; i < int(types.NamedChildCount()); i++ {
			param := types.NamedChild(i)
			if param.Type() == "type_parameter" && param.NamedChildCount() > 0 {
				names = append(names, param.NamedChild(0).Content(src))
			}
		}
		node.Meta[basetypes.MetaTypeParams] = names
	}
	for i := 0; i < int(ast.NamedChildCount()); i++ {
		switch ast.NamedChild(i).Type() {
		case "superclass", "super_interfaces", "extends_interfaces":
			node.Meta[basetypes.MetaJavaTypeHierarchyOpen] = true
		}
	}
	if ast.Type() != "method_declaration" {
		return
	}
	params := []string{}
	for _, param := range javaCallableParameterDeclarations(ast) {
		params = append(params, javasyntax.ParameterDeclaredType(param, src))
	}
	node.Meta[basetypes.MetaParamTypes] = params
	if node.Meta[basetypes.MetaIsInterface] == true {
		node.Meta[basetypes.MetaIsAbstract] = ast.ChildByFieldName("body") == nil && !javasyntax.MethodIsStatic(ast, src)
	}
}

// javaRawTypeExpression preserves type-variable shadowing selected by the shared lexical query.
func javaRawTypeExpression(raw string, node *sitter.Node, src []byte, result *basetypes.ExtractionResult) *basetypes.JavaTypeExpression {
	expression := &basetypes.JavaTypeExpression{RawType: raw}
	seen := make(map[string]bool)
	for _, name := range strings.FieldsFunc(raw, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '$' && r != '.'
	}) {
		if seen[name] {
			continue
		}
		seen[name] = true
		selected := javaLexicalLookup(result, node, name, basetypes.LexicalNamespaceType)
		if selected.State != basetypes.LexicalBound || selected.Binding.Kind != basetypes.LexicalType {
			continue
		}
		root := node
		for root.Parent() != nil {
			root = root.Parent()
		}
		site := javaBindingSite(root, selected.Binding.Declaration)
		if site != nil && site.Parent() != nil && site.Parent().Type() == "type_parameter" {
			expression.TypeVariables = append(expression.TypeVariables, name)
		}
	}
	return expression
}
