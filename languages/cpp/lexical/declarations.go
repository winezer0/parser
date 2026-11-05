package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

type declarationInput struct {
	owner, entry, declarator, name *tsitter.Node
	scope                          int
	kind, namespace                string
}

// DeclaratorIdentifier follows only the owning declarator, excluding nested arguments and parameters.
func DeclaratorIdentifier(node *tsitter.Node) *tsitter.Node {
	if node == nil || node.IsMissing() {
		return nil
	}
	switch node.Type() {
	case "identifier", "type_identifier", "field_identifier", "operator_name", "destructor_name":
		return node
	case "qualified_identifier":
		return DeclaratorIdentifier(node.ChildByFieldName("name"))
	}
	if child := node.ChildByFieldName("declarator"); child != nil {
		return DeclaratorIdentifier(child)
	}
	if (node.Type() == "parenthesized_declarator" || node.Type() == "reference_declarator") && node.NamedChildCount() > 0 {
		return DeclaratorIdentifier(node.NamedChild(0))
	}
	return nil
}

// DeclarationParameters returns the nearest function constructor to the owning declaration name.
func DeclarationParameters(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "parameter_list" {
		return node
	}
	child := node.ChildByFieldName("declarator")
	if child == nil && (node.Type() == "parenthesized_declarator" || node.Type() == "reference_declarator") {
		child = node.NamedChild(0)
	}
	if inner := DeclarationParameters(child); inner != nil {
		return inner
	}
	if node.Type() == "function_declarator" || node.Type() == "abstract_function_declarator" {
		return node.ChildByFieldName("parameters")
	}
	return nil
}

// functionDeclarator distinguishes callable declarations from variables containing a function type.
func functionDeclarator(node *tsitter.Node) bool {
	return declaratorOperator(node) == "function_declarator"
}

// declaratorOperator returns the first type constructor outward from the owned name.
func declaratorOperator(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	child := node.ChildByFieldName("declarator")
	if child == nil && (node.Type() == "parenthesized_declarator" || node.Type() == "reference_declarator") {
		child = node.NamedChild(0)
	}
	if inner := declaratorOperator(child); inner != "" {
		return inner
	}
	switch node.Type() {
	case "function_declarator", "pointer_declarator", "reference_declarator", "array_declarator":
		return node.Type()
	}
	return ""
}

// add keeps ordered versions and their exact overload declarations in the shared fact representation.
func (b *builder) add(fact basetypes.LexicalBindingFact) {
	if fact.Kind == basetypes.LexicalFunction {
		for i := len(b.Snapshot.Bindings) - 1; i >= 0; i-- {
			previous := b.Snapshot.Bindings[i]
			if previous.ScopeID == fact.ScopeID && previous.Name == fact.Name && previous.Namespace == fact.Namespace {
				if previous.Kind == basetypes.LexicalFunction {
					fact.AdditionalDeclarations = append([]basetypes.LexicalPosition{previous.Declaration}, previous.AdditionalDeclarations...)
				}
				break
			}
		}
	}
	b.Snapshot.Bindings = append(b.Snapshot.Bindings, fact)
}

// fact separates declaration identity, visibility, and initialization evidence.
func (b *builder) fact(input declarationInput) basetypes.LexicalBindingFact {
	return basetypes.LexicalBindingFact{Name: b.text(input.name), Kind: input.kind, Namespace: input.namespace, ScopeID: input.scope,
		Declaration: Position(input.name), VisibleFrom: endPosition(input.declarator), Ordered: true, Stable: true, TypeName: b.typeName(input.owner)}
}

// typeName preserves source type syntax while reserving unknown auto inference for the selected initializer adapter.
func (b *builder) typeName(node *tsitter.Node) string {
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	if name := typeNode.ChildByFieldName("name"); name != nil {
		return b.text(name)
	}
	name := strings.TrimSpace(b.text(typeNode))
	if name == "auto" {
		return ""
	}
	return name
}

// declaration handles each declarator and initializer independently in source order.
func (b *builder) declaration(node *tsitter.Node, scope int) {
	typeNode := node.ChildByFieldName("type")
	b.visit(typeNode, scope)
	for i := 0; i < int(node.NamedChildCount()); i++ {
		entry := node.NamedChild(i)
		if entry.Equal(typeNode) {
			continue
		}
		declarator := entry
		if entry.Type() == "init_declarator" {
			declarator = entry.ChildByFieldName("declarator")
		}
		if declarator != nil && declarator.Type() == "structured_binding_declarator" {
			b.structured(node, entry, declarator, scope)
			continue
		}
		name := DeclaratorIdentifier(declarator)
		if name == nil {
			continue
		}
		kind := basetypes.LexicalVariable
		if b.classes[scope] {
			kind = basetypes.LexicalField
		}
		if functionDeclarator(declarator) {
			kind = basetypes.LexicalFunction
		}
		b.declared(declarationInput{owner: node, entry: entry, declarator: declarator, name: name, scope: scope, kind: kind})
	}
}

// declared records one source slot and the environment in which its initializer executes.
func (b *builder) declared(input declarationInput) {
	fact := b.fact(input)
	value := input.entry.ChildByFieldName("value")
	if value == nil && input.owner.Type() == "field_declaration" {
		value = input.owner.ChildByFieldName("default_value")
	}
	if fact.TypeName == "" && value != nil {
		fact.TypeName = b.initializerType(value)
	}
	if input.kind == basetypes.LexicalFunction || input.kind == basetypes.LexicalField || input.scope == 1 || value != nil || b.defaultConstructed(input) {
		at := fact.VisibleFrom
		if value != nil {
			at = endPosition(value)
		}
		fact.InitializedAt = &at
	} else {
		at := b.Snapshot.Scopes[input.scope-1].End
		fact.InitializedAt = &at
	}
	if value != nil && value.Type() == "lambda_expression" && fact.TypeName == "" && input.declarator.Type() == "identifier" {
		at := Position(value)
		fact.CallableDeclaration = &at
	}
	b.add(fact)
	b.addQualified(fact, input.scope)
	if input.kind == basetypes.LexicalFunction {
		own := b.scope(input.declarator, input.scope, basetypes.LexicalFunction)
		b.parameters(DeclarationParameters(input.declarator), own)
	}
	if value != nil && b.classes[input.scope] {
		own := b.scope(value, input.scope, basetypes.LexicalBlock)
		b.completions[input.scope] = append(b.completions[input.scope], own)
		b.visit(value, own)
	} else {
		b.visit(value, input.scope)
	}
}

// initializerType records only syntax-proven direct value copies and constructions.
func (b *builder) initializerType(value *tsitter.Node) string {
	if value.Type() == "identifier" {
		selected := b.lookup(b.text(value), "", value)
		if selected.State == basetypes.LexicalBound {
			return selected.Binding.TypeName
		}
		return ""
	}
	var typeNode *tsitter.Node
	if value.Type() == "new_expression" {
		typeNode = value.ChildByFieldName("type")
	} else if value.Type() == "call_expression" {
		typeNode = value.ChildByFieldName("function")
	}
	if typeNode == nil {
		return ""
	}
	selected := b.lookup(b.text(typeNode), "", typeNode)
	if selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalType {
		return selected.Binding.TypeName
	}
	if value.Type() == "new_expression" && selected.State == basetypes.LexicalAbsent {
		return b.text(typeNode)
	}
	return ""
}

// defaultConstructed recognizes class objects without treating uninitialized pointers as values.
func (b *builder) defaultConstructed(input declarationInput) bool {
	if input.declarator == nil || input.declarator.Type() != "identifier" {
		return false
	}
	typeNode := input.owner.ChildByFieldName("type")
	if typeNode == nil || typeNode.Type() != "type_identifier" {
		return false
	}
	selected := b.lookup(b.text(typeNode), basetypes.LexicalNamespaceTag, typeNode)
	if selected.State != basetypes.LexicalBound {
		alias := b.lookup(b.text(typeNode), "", typeNode)
		if alias.State == basetypes.LexicalBound && alias.Binding.Kind == basetypes.LexicalType {
			selected = b.lookup(alias.Binding.TypeName, basetypes.LexicalNamespaceTag, typeNode)
		}
	}
	return selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalType
}

// addQualified records explicit namespace/class paths without turning block locals into qualified members.
func (b *builder) addQualified(fact basetypes.LexicalBindingFact, scope int) {
	path, exists := b.paths[scope]
	if !exists || path == "" {
		return
	}
	fact.Name = path + "::" + fact.Name
	fact.ScopeID = 1
	b.add(fact)
}

// function preserves a declaration slot and a distinct parameter/body environment.
func (b *builder) function(node *tsitter.Node, parent int) {
	declarator := node.ChildByFieldName("declarator")
	name := DeclaratorIdentifier(declarator)
	if name == nil {
		b.Incomplete("unresolved C++ function declarator")
		return
	}
	input := declarationInput{owner: node, entry: node, declarator: declarator, name: name, scope: parent, kind: basetypes.LexicalFunction}
	fact := b.fact(input)
	at := fact.VisibleFrom
	fact.InitializedAt = &at
	b.add(fact)
	b.addQualified(fact, parent)
	own := b.scope(node, parent, basetypes.LexicalFunction)
	if enclosing := node.Parent(); enclosing != nil && enclosing.Type() == cppTemplateDeclaration {
		// Direct parameter and local slots remain known; dependent outer lookup stays dynamic.
		outer := b.Snapshot.Scopes[parent-1].ParentID
		b.Snapshot.Scopes[own-1].Dynamic = b.Snapshot.Scopes[outer-1].Dynamic
	}
	b.thisParameter(node, name, parent, own)
	if b.classes[parent] {
		b.completions[parent] = append(b.completions[parent], own)
	}
	b.parameters(DeclarationParameters(declarator), own)
	b.children(node.ChildByFieldName("body"), own)
}

// thisParameter records the implicit receiver only for a proven class-owned definition.
func (b *builder) thisParameter(node, name *tsitter.Node, parent, own int) {
	receiver := ""
	if b.classes[parent] {
		receiver = b.paths[parent]
	} else if declarator := node.ChildByFieldName("declarator"); declarator != nil {
		declarator = declarator.ChildByFieldName("declarator")
		if declarator != nil && declarator.Type() == "qualified_identifier" {
			if scope := declarator.ChildByFieldName("scope"); scope != nil {
				selected := b.lookup(b.text(scope), basetypes.LexicalNamespaceTag, node)
				if selected.State == basetypes.LexicalBound {
					receiver = selected.Binding.TypeName
				}
			}
		}
	}
	if receiver == "" {
		return
	}
	at := b.Snapshot.Scopes[own-1].Start
	b.add(basetypes.LexicalBindingFact{Name: "this", ScopeID: own, Kind: basetypes.LexicalParameter, VisibleFrom: at, InitializedAt: &at, TypeName: receiver, Stable: true, Implicit: true})
}

// parameters binds each parameter after its own declarator and before later default arguments.
func (b *builder) parameters(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		parameter := node.NamedChild(i)
		declarator := parameter.ChildByFieldName("declarator")
		name := DeclaratorIdentifier(declarator)
		if name == nil {
			continue
		}
		fact := b.fact(declarationInput{owner: parameter, declarator: declarator, name: name, scope: scope, kind: basetypes.LexicalParameter})
		at := fact.VisibleFrom
		fact.InitializedAt = &at
		b.add(fact)
		b.visit(parameter.ChildByFieldName("default_value"), scope)
	}
}
