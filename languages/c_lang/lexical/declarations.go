package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// declaration records each declarator independently in source order.
func (b *builder) declaration(node *tsitter.Node, scope int) {
	typeNode := node.ChildByFieldName("type")
	b.visit(typeNode, scope)
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Equal(typeNode) {
			continue
		}
		declarator := child
		if child.Type() == "init_declarator" {
			declarator = child.ChildByFieldName("declarator")
		}
		if name := DeclaratorIdentifier(declarator); name != nil {
			b.emitDeclaration(declarationInput{declaration: node, entry: child, declarator: declarator, name: name, scope: scope})
		}
	}
}

type declarationInput struct {
	declaration, entry, declarator, name *tsitter.Node
	scope                                int
}

// emitDeclaration separates declaration visibility from initializer execution.
func (b *builder) emitDeclaration(input declarationInput) {
	kind := basetypes.LexicalVariable
	if input.declaration.Type() == "type_definition" {
		kind = basetypes.LexicalType
	} else if DeclaratorIsFunction(input.declarator) {
		kind = basetypes.LexicalFunction
	}
	fact := b.binding(kind, "", input.name, input.declarator, input.scope)
	fact.TypeName = b.declarationType(input.declaration)
	if kind != basetypes.LexicalVariable || input.scope == 1 || b.staticStorage(input.declaration) {
		at := fact.VisibleFrom
		fact.InitializedAt = &at
	}
	if value := input.entry.ChildByFieldName("value"); value != nil {
		at := position(value, true)
		fact.InitializedAt = &at
		if event := b.callableValue(value, at); event.CallableDeclaration.Line > 0 {
			fact.Events = append(fact.Events, event)
		}
	}
	b.add(fact)
	b.prototypeParameters(input.declarator, input.scope)
	b.visit(input.entry.ChildByFieldName("value"), input.scope)
}

// staticStorage reads the storage-class token without inspecting initializer text.
func (b *builder) staticStorage(node *tsitter.Node) bool {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == "storage_class_specifier" && b.text(child) == "static" {
			return true
		}
	}
	return false
}

// DeclaratorIsFunction distinguishes an actual function from a pointer or array containing a function type.
func DeclaratorIsFunction(node *tsitter.Node) bool {
	return declaratorOperator(node) == "function_declarator"
}

// declaratorOperator returns the first type constructor outward from the owned identifier.
func declaratorOperator(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	child := node.ChildByFieldName("declarator")
	if child == nil && node.Type() == "parenthesized_declarator" {
		child = node.NamedChild(0)
	}
	if inner := declaratorOperator(child); inner != "" {
		return inner
	}
	switch node.Type() {
	case "function_declarator", "pointer_declarator", "array_declarator":
		return node.Type()
	}
	return ""
}

// function binds the name before its body while keeping definition parameters in the function scope.
func (b *builder) function(node *tsitter.Node, parent int) {
	declarator := node.ChildByFieldName("declarator")
	name := DeclaratorIdentifier(declarator)
	if name == nil {
		b.Incomplete("C function has no provable declarator")
		return
	}
	fact := b.binding(basetypes.LexicalFunction, "", name, declarator, parent)
	at := fact.VisibleFrom
	fact.InitializedAt = &at
	fact.TypeName = b.declarationType(node)
	b.add(fact)
	own := b.scope(node, parent, basetypes.LexicalFunction)
	b.parameters(DeclarationParameters(declarator), own)
	b.children(node.ChildByFieldName("body"), own)
}

// DeclarationParameters selects the nearest function constructor outward from the owned declarator name.
func DeclarationParameters(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "parameter_list" {
		return node
	}
	child := node.ChildByFieldName("declarator")
	if child == nil && node.Type() == "parenthesized_declarator" {
		child = node.NamedChild(0)
	}
	if inner := DeclarationParameters(child); inner != nil {
		return inner
	}
	if node.Type() == "function_declarator" {
		return node.ChildByFieldName("parameters")
	}
	return nil
}

// prototypeParameters confines every prototype's parameter names to its declarator.
func (b *builder) prototypeParameters(node *tsitter.Node, parent int) {
	if node == nil {
		return
	}
	if node.Type() == "function_declarator" {
		own := b.scope(node, parent, basetypes.LexicalFunction)
		b.parameters(node.ChildByFieldName("parameters"), own)
	}
	child := node.ChildByFieldName("declarator")
	if child == nil && node.Type() == "parenthesized_declarator" {
		child = node.NamedChild(0)
	}
	b.prototypeParameters(child, parent)
}

// parameters records ordered parameter declaration points and nested function prototype scopes.
func (b *builder) parameters(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		parameter := node.NamedChild(i)
		if parameter.Type() == "identifier" {
			b.Snapshot.Scopes[scope-1].Dynamic = true
			b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, "unresolved old-style C parameter declarations")
		}
		if parameter.Type() != "parameter_declaration" {
			continue
		}
		b.visit(parameter.ChildByFieldName("type"), scope)
		declarator := parameter.ChildByFieldName("declarator")
		name := DeclaratorIdentifier(declarator)
		if name == nil {
			continue
		}
		fact := b.binding(basetypes.LexicalParameter, "", name, declarator, scope)
		at := fact.VisibleFrom
		fact.InitializedAt = &at
		fact.TypeName = b.declarationType(parameter)
		b.add(fact)
		b.prototypeParameters(declarator, scope)
	}
}
