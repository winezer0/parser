package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

type bindingSpec struct {
	kind, typeName, namespace string
	ready                     bool
	overload                  bool
	initializer               *tsitter.Node
}

// bind reserves the whole declaration space and separately records initialization.
func (b *builder) bind(name *tsitter.Node, scope int, spec bindingSpec) {
	if name == nil {
		return
	}
	if index, exists := b.BindingNamespace(scope, b.text(name), spec.namespace); exists {
		previous := &b.Snapshot.Bindings[index]
		if previous.Kind == basetypes.LexicalFunction && spec.overload {
			previous.AdditionalDeclarations = append(previous.AdditionalDeclarations, position(name, false))
			return
		}
		previous.InitializedAt = nil
		return
	}
	start := b.Snapshot.Scopes[scope-1].Start
	initialized := b.Snapshot.Scopes[scope-1].End
	if spec.ready {
		initialized = start
	} else if spec.initializer != nil {
		initialized = position(spec.initializer, true)
	}
	index := b.AddBinding(basetypes.LexicalBindingFact{Name: b.text(name), Namespace: spec.namespace, ScopeID: scope, Kind: spec.kind, Declaration: position(name, false), VisibleFrom: start, InitializedAt: &initialized, TypeName: spec.typeName, Stable: spec.ready})
	if spec.initializer != nil && spec.initializer.Type() == csharpCallableLiteral {
		b.AddEvent(index, basetypes.LexicalBindingEvent{At: initialized, State: basetypes.LexicalBound, CallableDeclaration: position(spec.initializer, false)})
	}
}

const csharpCallableLiteral = "lambda_expression"

// class exposes local members before an inheritance uncertainty boundary.
func (b *builder) class(node *tsitter.Node, parent int) {
	name := node.ChildByFieldName("name")
	for _, namespace := range []string{"", basetypes.LexicalNamespaceType} {
		b.bind(name, parent, bindingSpec{kind: basetypes.LexicalType, namespace: namespace, typeName: b.text(name), ready: true})
	}
	barrier := b.scope(node, parent, basetypes.LexicalClass)
	if node.Type() == "record_declaration" {
		b.Snapshot.Scopes[barrier-1].Dynamic = true
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == "base_list" {
			b.Snapshot.Scopes[barrier-1].Dynamic = true
		}
		if child.Type() == "modifier" && b.text(child) == "partial" {
			b.Snapshot.Scopes[barrier-1].Dynamic = true
		}
		if child.Type() == "parameter_list" {
			b.Incomplete("unsupported C# primary constructor")
		}
	}
	scope := b.scope(node, barrier, basetypes.LexicalClass)
	b.children(node, scope)
}

// callable makes parameters visible only in the callable body.
func (b *builder) callable(node *tsitter.Node, parent int) {
	if node.Type() == "method_declaration" || node.Type() == "local_function_statement" {
		b.bind(node.ChildByFieldName("name"), parent, bindingSpec{kind: basetypes.LexicalFunction, ready: true, overload: node.Type() == "method_declaration"})
	}
	header := b.scope(node, parent, basetypes.LexicalFunction)
	if parameters := node.ChildByFieldName("type_parameters"); parameters != nil {
		b.children(parameters, header)
	}
	body := node.ChildByFieldName("body")
	if body == nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if child := node.NamedChild(i); child.Type() == "block" {
				body = child
			}
		}
	}
	if body == nil {
		return
	}
	scope := b.scope(body, header, basetypes.LexicalFunction)
	if node.Type() == "local_function_statement" || node.Type() == "lambda_expression" || node.Type() == "anonymous_method_expression" {
		b.Snapshot.Scopes[scope-1].Deferred = true
	}
	b.parameters(node.ChildByFieldName("parameters"), scope)
	b.visitBody(body, scope)
}

// visitBody dispatches expression bodies without introducing an extra block.
func (b *builder) visitBody(body *tsitter.Node, scope int) {
	if body.Type() == "block" {
		b.children(body, scope)
		return
	}
	b.visit(body, scope)
}

// parameters collects explicit and implicit parameter declarations.
func (b *builder) parameters(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	if node.Type() == "parameter_list" || node.Type() == "bracketed_parameter_list" {
		b.bind(node.ChildByFieldName("name"), scope, bindingSpec{kind: basetypes.LexicalParameter, ready: true, typeName: b.text(node.ChildByFieldName("type"))})
	}
	if node.Type() == "parameter" || node.Type() == "implicit_parameter" {
		name := node.ChildByFieldName("name")
		if node.Type() == "implicit_parameter" {
			name = node
		}
		ready := true
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if child := node.NamedChild(i); child.Type() == "modifier" && b.text(child) == "out" {
				ready = false
			}
		}
		b.bind(name, scope, bindingSpec{kind: basetypes.LexicalParameter, ready: ready, typeName: b.text(node.ChildByFieldName("type"))})
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.parameters(node.NamedChild(i), scope)
	}
}

// variables gives each declarator its own initializer and exact name token.
func (b *builder) variables(node *tsitter.Node, scope int) {
	kind := basetypes.LexicalVariable
	if node.Parent() != nil && (node.Parent().Type() == "field_declaration" || node.Parent().Type() == "event_field_declaration") {
		kind = basetypes.LexicalField
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		declaration := node.NamedChild(i)
		if declaration.Type() != "variable_declarator" {
			continue
		}
		name := declaration.ChildByFieldName("name")
		if name == nil {
			b.Incomplete("unsupported C# variable deconstruction")
			continue
		}
		var initializer *tsitter.Node
		for j := 0; j < int(declaration.NamedChildCount()); j++ {
			child := declaration.NamedChild(j)
			if name != nil && child.StartByte() > name.EndByte() {
				initializer = child
			}
		}
		b.bind(name, scope, bindingSpec{kind: kind, typeName: b.variableType(node, initializer), ready: kind == basetypes.LexicalField, initializer: initializer})
		b.visit(initializer, scope)
	}
}

// variableType preserves explicit types and syntax-proven object construction types.
func (b *builder) variableType(node, initializer *tsitter.Node) string {
	typeName := b.text(node.ChildByFieldName("type"))
	if typeName != "var" {
		return typeName
	}
	if initializer != nil && initializer.Type() == "object_creation_expression" {
		return b.text(initializer.ChildByFieldName("type"))
	}
	return ""
}

// foreach evaluates the collection outside the iteration variable's scope.
func (b *builder) foreach(node *tsitter.Node, parent int) {
	b.visit(node.ChildByFieldName("right"), parent)
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	scope := b.scope(body, parent, basetypes.LexicalControl)
	name := node.ChildByFieldName("left")
	if name == nil || name.Type() != "identifier" {
		b.Incomplete("unsupported C# foreach deconstruction")
		return
	}
	b.bind(name, scope, bindingSpec{kind: basetypes.LexicalVariable, ready: true, typeName: b.text(node.ChildByFieldName("type"))})
	b.visit(body, scope)
}
