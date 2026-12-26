package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
	"github.com/winezer0/parser/tsitter"
)

const (
	rustCallableIdentifierSyntax = "identifier"
	rustCallableClosureSyntax    = "closure_expression"
)

// pattern distinguishes binding positions from paths, labels, and constants.
func (b *builder) pattern(node *tsitter.Node, scope int, spec bindingSpec) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "identifier", "shorthand_field_identifier":
		if b.ambiguousPattern(b.text(node), scope) {
			b.boundary(scope, "unresolved Rust pattern constant or binding")
			return
		}
		if !b.constantPattern(b.text(node), scope) {
			b.bind(node, scope, spec)
		}
	case "scoped_identifier", "scoped_type_identifier", "type_identifier", "field_identifier", "remaining_field_pattern", "range_pattern", "literal_pattern":
		return
	case "field_pattern":
		if pattern := node.ChildByFieldName("pattern"); pattern != nil {
			b.pattern(pattern, scope, spec)
		} else {
			b.bind(node.ChildByFieldName("name"), scope, spec)
		}
	case "match_pattern":
		condition := node.ChildByFieldName("condition")
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if condition == nil || !child.Equal(condition) {
				b.pattern(child, scope, spec)
			}
		}
	case "tuple_struct_pattern", "struct_pattern":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			typeNode := node.ChildByFieldName("type")
			if typeNode == nil || !child.Equal(typeNode) {
				b.pattern(child, scope, spec)
			}
		}
	case "or_pattern":
		b.boundary(scope, "unsupported Rust alternative pattern bindings")
	default:
		for i := 0; i < int(node.NamedChildCount()); i++ {
			b.pattern(node.NamedChild(i), scope, spec)
		}
	}
}

// ambiguousPattern refuses imported constants and prelude constructors without category evidence.
func (b *builder) ambiguousPattern(name string, scope int) bool {
	if name == "None" {
		return true
	}
	for id := scope; id != 0; id = b.Snapshot.Scopes[id-1].ParentID {
		for _, item := range b.items[id] {
			if item.Name == name && item.Namespace == "" {
				return item.Kind == basetypes.LexicalImport || item.Kind == basetypes.LexicalFunction && item.TypeName != ""
			}
		}
		if id == b.modules[scope] {
			break
		}
	}
	return false
}

// constantPattern preserves syntactically declared constants instead of inventing locals.
func (b *builder) constantPattern(name string, scope int) bool {
	for id := scope; id != 0; id = b.Snapshot.Scopes[id-1].ParentID {
		for _, item := range b.items[id] {
			if item.Name == name && item.Namespace == "" {
				return item.Kind == basetypes.LexicalConstant
			}
		}
		if id == b.modules[scope] {
			break
		}
	}
	return false
}

// let keeps the initializer in the old environment and activates the new pattern afterwards.
func (b *builder) let(node *tsitter.Node, scope int) {
	value := node.ChildByFieldName("value")
	b.visit(value, scope)
	spec := bindingSpec{kind: basetypes.LexicalVariable, typeName: b.text(node.ChildByFieldName("type")), initialized: value != nil, ordered: true, stable: !strings.Contains(b.text(node), "let mut "), visible: position(node, true)}
	pattern := node.ChildByFieldName("pattern")
	if spec.stable && pattern != nil && pattern.Type() == "identifier" {
		spec.callableDeclaration = b.callableInitializer(value)
	}
	b.pattern(pattern, scope, spec)
	if alternative := node.ChildByFieldName("alternative"); alternative != nil {
		b.visit(alternative, scope)
	}
}

// callableInitializer preserves a selected immutable function value for persisted consumers.
func (b *builder) callableInitializer(value *tsitter.Node) *basetypes.LexicalPosition {
	if value == nil {
		return nil
	}
	if value.Type() == rustCallableClosureSyntax {
		at := position(value, false)
		return &at
	}
	if value.Type() != rustCallableIdentifierSyntax {
		return nil
	}
	query, err := sharedIndex(b.Snapshot)
	if err != nil {
		return nil
	}
	lookup := query.Lookup(b.text(value), position(value, false))
	if lookup.State != basetypes.LexicalBound || lookup.Dynamic || lookup.Deferred || !lookup.Binding.Stable {
		return nil
	}
	if lookup.Binding.Kind == basetypes.LexicalFunction {
		at := lookup.Binding.Declaration
		return &at
	}
	return lookup.Binding.CallableDeclaration
}

// conditional confines if-let and while-let bindings to their successful body.
func (b *builder) conditional(node *tsitter.Node, scope int) {
	condition := node.ChildByFieldName("condition")
	if condition == nil || condition.Type() != "let_condition" {
		if condition != nil && strings.Contains(b.text(condition), "let ") {
			b.boundary(scope, "unsupported Rust let chain")
			return
		}
		b.children(node, scope)
		return
	}
	b.visit(condition.ChildByFieldName("value"), scope)
	body := node.ChildByFieldName("consequence")
	if node.Type() == "while_expression" {
		body = node.ChildByFieldName("body")
	}
	if body != nil {
		own := b.scope(body, scope, basetypes.LexicalControl)
		b.pattern(condition.ChildByFieldName("pattern"), own, bindingSpec{kind: basetypes.LexicalVariable, initialized: true, ordered: true, stable: true})
		b.container(body, own)
	}
	b.visit(node.ChildByFieldName("alternative"), scope)
}

// forLoop evaluates the iterable before introducing the iteration pattern.
func (b *builder) forLoop(node *tsitter.Node, scope int) {
	b.visit(node.ChildByFieldName("value"), scope)
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	own := b.scope(body, scope, basetypes.LexicalControl)
	b.pattern(node.ChildByFieldName("pattern"), own, bindingSpec{kind: basetypes.LexicalVariable, initialized: true, ordered: true, stable: true})
	b.container(body, own)
}

// matchArm shares pattern bindings with its guard and value, never adjacent arms.
func (b *builder) matchArm(node *tsitter.Node, scope int) {
	own := b.scope(node, scope, basetypes.LexicalClause)
	pattern := node.ChildByFieldName("pattern")
	b.pattern(pattern, own, bindingSpec{kind: basetypes.LexicalVariable, initialized: true, ordered: true, stable: true})
	if pattern != nil {
		b.visit(pattern.ChildByFieldName("condition"), own)
	}
	b.visit(node.ChildByFieldName("value"), own)
}

// assignment records initialization only for the exact already-selected local slot.
func (b *builder) assignment(node *tsitter.Node, scope int) {
	b.children(node, scope)
	left := node.ChildByFieldName("left")
	if left == nil || left.Type() != "identifier" {
		return
	}
	query, err := sharedIndex(b.Snapshot)
	if err != nil {
		return
	}
	lookup := query.Lookup(b.text(left), position(left, false))
	if lookup.Binding.Declaration.Line == 0 {
		return
	}
	for i := range b.Snapshot.Bindings {
		binding := &b.Snapshot.Bindings[i]
		if binding.ScopeID == lookup.Binding.ScopeID && binding.Declaration == lookup.Binding.Declaration {
			state := basetypes.LexicalBound
			// A conditional write cannot uninitialize an already occupied slot.
			if lookup.State != basetypes.LexicalBound && b.uncertainWrite(node, scope, binding.ScopeID) {
				state = basetypes.LexicalUnknown
			}
			binding.Events = append(binding.Events, basetypes.LexicalBindingEvent{At: position(node, true), State: state})
			binding.Stable = false
			binding.CallableDeclaration = nil
			return
		}
	}
}

// uncertainWrite prevents conditional or delayed execution from establishing initialization.
func (b *builder) uncertainWrite(node *tsitter.Node, scope, target int) bool {
	for id := scope; id != target && id != 0; id = b.Snapshot.Scopes[id-1].ParentID {
		if b.Snapshot.Scopes[id-1].Deferred {
			return true
		}
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "if_expression", "while_expression", "for_expression", "match_arm":
			return true
		case "function_item", "closure_expression", callsyntax.RustAsyncBlock:
			return false
		}
	}
	return false
}
