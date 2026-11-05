package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsitter"
)

type bindingSpec struct {
	namespace, kind, typeName string
	visible, initialized      *basetypes.LexicalPosition
	ordered, implicit         bool
}

// bind retains the first declaration and every distinct overload position.
func (b *builder) bind(name *tsitter.Node, env environment, spec bindingSpec) {
	if name == nil || name.Content(b.source) == "_" {
		return
	}
	at := position(name, false)
	visible := b.Snapshot.Scopes[env.scope-1].Start
	if spec.visible != nil {
		visible = *spec.visible
	}
	initialized := visible
	if spec.initialized != nil {
		initialized = *spec.initialized
	}
	fact := basetypes.LexicalBindingFact{Name: name.Content(b.source), Namespace: spec.namespace, Kind: spec.kind, ScopeID: env.scope, Declaration: at, VisibleFrom: visible, InitializedAt: &initialized, TypeName: spec.typeName, Stable: true, Ordered: spec.ordered, Implicit: spec.implicit}
	if spec.implicit {
		fact.Declaration = basetypes.LexicalPosition{}
	}
	if index, ok := b.BindingNamespace(env.scope, fact.Name, fact.Namespace); ok {
		previous := &b.Snapshot.Bindings[index]
		if spec.namespace == basetypes.LexicalNamespaceMethod && previous.Declaration != at {
			previous.AdditionalDeclarations = append(previous.AdditionalDeclarations, at)
		}
		return
	}
	b.AddBinding(fact)
}

// class registers the type outside its body and keeps inherited uncertainty below own members.
func (b *builder) class(node *tsitter.Node, env environment) {
	name := node.ChildByFieldName("name")
	at := position(node, false)
	spec := bindingSpec{namespace: basetypes.LexicalNamespaceType, kind: basetypes.LexicalType}
	if !env.member && node.Parent() != nil && node.Parent().Type() != "program" {
		spec.visible = &at
		spec.ordered = true
	}
	b.bind(name, env, spec)
	own := b.scope(node, env, basetypes.LexicalClass)
	if inheritedMembers(node) {
		b.Snapshot.Scopes[own.scope-1].Dynamic = true
		own = b.scope(node, own, basetypes.LexicalClass)
	}
	own.member = true
	b.typeParameters(node, own)
	if parameters := node.ChildByFieldName("parameters"); parameters != nil {
		b.recordComponents(parameters, own)
	}
	if body := node.ChildByFieldName("body"); body != nil {
		b.children(body, own)
	}
}

// inheritedMembers keeps generated and unresolved inherited methods behind an explicit boundary.
func inheritedMembers(node *tsitter.Node) bool {
	if node.Type() == "record_declaration" || node.Type() == "enum_declaration" || node.Type() == "annotation_type_declaration" {
		return true
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		switch node.NamedChild(i).Type() {
		case "superclass", "super_interfaces", "extends_interfaces":
			return true
		}
	}
	return false
}

// typeParameters declares type names independently of value parameters.
func (b *builder) typeParameters(node *tsitter.Node, env environment) {
	parameters := node.ChildByFieldName("type_parameters")
	if parameters == nil {
		return
	}
	visible := position(parameters, false)
	for i := 0; i < int(parameters.NamedChildCount()); i++ {
		param := parameters.NamedChild(i)
		for j := 0; j < int(param.NamedChildCount()); j++ {
			name := param.NamedChild(j)
			if name.Type() == "type_identifier" {
				b.bind(name, env, bindingSpec{namespace: basetypes.LexicalNamespaceType, kind: basetypes.LexicalType, visible: &visible, initialized: &visible, ordered: true})
				break
			}
		}
	}
}

// callable creates parameter and type-parameter environments without treating constructors as methods.
func (b *builder) callable(node *tsitter.Node, env environment) {
	if node.Type() == "method_declaration" {
		b.bind(node.ChildByFieldName("name"), env, bindingSpec{namespace: basetypes.LexicalNamespaceMethod, kind: basetypes.LexicalFunction})
	}
	own := b.scope(node, env, basetypes.LexicalFunction)
	b.typeParameters(node, own)
	visible := position(node, true)
	if body := node.ChildByFieldName("body"); body != nil {
		visible = position(body, false)
	}
	b.parameters(syntax.FormalParameters(node), own, visible)
	if body := node.ChildByFieldName("body"); body != nil {
		b.visit(body, own)
	}
}

// parameters accepts typed, inferred and single-identifier lambda parameter lists.
func (b *builder) parameters(node *tsitter.Node, env environment, visible basetypes.LexicalPosition) {
	if node == nil {
		return
	}
	if node.Type() == "identifier" {
		b.bind(node, env, bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: basetypes.LexicalParameter, visible: &visible, initialized: &visible, ordered: true})
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		param := node.NamedChild(i)
		name := parameterName(param)
		b.bind(name, env, bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: basetypes.LexicalParameter, typeName: syntax.ParameterDeclaredType(param, b.source), visible: &visible, initialized: &visible, ordered: true})
	}
}

// parameterName preserves the name token rather than the whole parameter declaration position.
func parameterName(node *tsitter.Node) *tsitter.Node {
	if node.Type() == "identifier" {
		return node
	}
	if name := node.ChildByFieldName("name"); name != nil {
		return name
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == "variable_declarator" {
			return child.ChildByFieldName("name")
		}
	}
	return nil
}

// variables records each declaration point before visiting its own initializer.
func (b *builder) variables(node *tsitter.Node, env environment) {
	kind := basetypes.LexicalVariable
	field := node.Type() != "local_variable_declaration"
	if field {
		kind = basetypes.LexicalField
	}
	raw := ""
	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		raw = typeNode.Content(b.source)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		item := node.NamedChild(i)
		if item.Type() != "variable_declarator" {
			continue
		}
		name, value := item.ChildByFieldName("name"), item.ChildByFieldName("value")
		if name == nil {
			continue
		}
		spec := bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: kind, typeName: raw, ordered: !field}
		if !field {
			at, end := position(name, false), b.Snapshot.Scopes[env.scope-1].End
			if value != nil {
				end = position(value, true)
			}
			spec.visible, spec.initialized = &at, &end
		}
		if strings.TrimSpace(raw) == "var" {
			spec.typeName = syntax.ConstructedReceiverType(value, b.source)
		}
		b.bind(name, env, spec)
		b.callableInitializer(name, value, env)
		b.visit(value, env)
	}
}

// recordComponents represents implicit component fields without fabricating source positions.
func (b *builder) recordComponents(parameters *tsitter.Node, env environment) {
	for i := 0; i < int(parameters.NamedChildCount()); i++ {
		param := parameters.NamedChild(i)
		b.bind(parameterName(param), env, bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: basetypes.LexicalField, typeName: syntax.ParameterDeclaredType(param, b.source), implicit: true})
	}
}
