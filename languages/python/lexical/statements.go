package lexical

import (
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	sitter "github.com/winezer0/parser/tsitter"
)

// walk emits state changes after expression evaluation while isolating nested code blocks.
func (b *builder) walk(node *sitter.Node, state walkState) {
	if node == nil {
		return
	}
	if blockBoundary(node) {
		switch node.Type() {
		case "function_definition", "lambda", "class_definition":
			b.callable(node, state)
		default:
			b.comprehension(node, state)
		}
		return
	}
	if conditional(node) || conditionalArm(node) {
		state.joins = append(append([]*sitter.Node(nil), state.joins...), node)
	}
	if node.Type() == "for_statement" {
		b.loop(node, state)
		return
	}
	if node.Type() == "except_clause" {
		b.except(node, state)
		return
	}
	children(node, func(child *sitter.Node) { b.walk(child, state) })
	switch node.Type() {
	case "assignment", "augmented_assignment":
		if node.ChildByFieldName("right") != nil {
			b.writeNames(boundNames(node.ChildByFieldName("left")), node, basetypes.LexicalVariable, basetypes.LexicalBound, state)
		}
		b.dynamicWrite(node, state.scope)
	case "named_expression":
		state.scope = b.walrusScope(state.scope)
		b.writeNames(boundNames(node.ChildByFieldName("name")), node, basetypes.LexicalVariable, basetypes.LexicalBound, state)
	case "as_pattern":
		b.writeNames(boundNames(node.ChildByFieldName("alias")), node, basetypes.LexicalVariable, basetypes.LexicalBound, state)
	case "delete_statement":
		children(node, func(child *sitter.Node) {
			b.writeNames(boundNames(child), node, basetypes.LexicalVariable, basetypes.LexicalUninitialized, state)
		})
		b.dynamicWrite(node, state.scope)
	case "case_pattern":
		b.writeNames(patternNames(node), node, basetypes.LexicalVariable, basetypes.LexicalUnknown, state)
	case "import_statement", "import_from_statement":
		b.importWrite(node, state)
	case "wildcard_import":
		b.dynamic(state.scope, "Python wildcard import")
	case "call":
		if fn := node.ChildByFieldName("function"); fn != nil && (fn.Content(b.src) == "exec" || fn.Content(b.src) == "eval") {
			b.dynamic(state.scope, "dynamic Python execution")
		}
	case "type_alias_statement":
		b.writeNames(aliasNames(node.ChildByFieldName("left")), node, basetypes.LexicalType, basetypes.LexicalUnknown, state)
	case "type_parameter":
		b.dynamicAnnotation(node, state.scope)
	}
}

// conditional identifies statements whose writes do not prove subsequent initialization.
func conditional(node *sitter.Node) bool {
	switch node.Type() {
	case "if_statement", "for_statement", "while_statement", "try_statement", "match_statement", "conditional_expression", "boolean_operator":
		return true
	default:
		return false
	}
}

// writeNames records known direct writes and conservative joins after their owning control statements.
func (b *builder) writeNames(names []*sitter.Node, node *sitter.Node, kind, status string, state walkState) {
	for _, name := range names {
		index := b.declare(name, state.scope, kind)
		b.writes[index]++
		binding := b.Snapshot.Bindings[index]
		at := position(node, true)
		if binding.ScopeID != state.scope {
			at = b.Snapshot.Scopes[binding.ScopeID-1].Start
			status = basetypes.LexicalUnknown
		}
		event := basetypes.LexicalBindingEvent{At: at, State: status, Kind: kind, Declaration: position(name, false)}
		if value := node.ChildByFieldName(pythonCallableValueField); value != nil && value.Type() == pythonCallableLambda {
			event.CallableDeclaration = position(value, false)
		}
		b.AddEvent(index, event)
		b.joins(index, state.joins)
	}
}

const (
	pythonCallableValueField = "right"
	pythonCallableLambda     = "lambda"
)

// joins records uncertainty at each enclosing control-flow exit.
func (b *builder) joins(index int, joins []*sitter.Node) {
	for _, join := range joins {
		b.AddEvent(index, basetypes.LexicalBindingEvent{At: position(join, true), State: basetypes.LexicalUnknown})
	}
}

// loop evaluates the iterable before introducing the iteration target in the body.
func (b *builder) loop(node *sitter.Node, state walkState) {
	if right := node.ChildByFieldName("right"); right != nil {
		b.walk(right, state)
	}
	if body := node.ChildByFieldName("body"); body != nil {
		b.writeNames(boundNames(node.ChildByFieldName("left")), node.ChildByFieldName("left"), basetypes.LexicalVariable, basetypes.LexicalBound, state)
		b.walk(body, state)
	}
	if alternative := node.ChildByFieldName("alternative"); alternative != nil {
		b.walk(alternative, state)
	}
}

// except initializes an exception alias at handler entry and clears it on exit.
func (b *builder) except(node *sitter.Node, state walkState) {
	value := node.ChildByFieldName("value")
	var names []*sitter.Node
	if value != nil && value.Type() == "as_pattern" {
		names = boundNames(value.ChildByFieldName("alias"))
	}
	if value != nil {
		b.walk(value, state)
	}
	children(node, func(child *sitter.Node) {
		if value == nil || !child.Equal(value) {
			b.walk(child, state)
		}
	})
	b.writeNames(names, node, basetypes.LexicalVariable, basetypes.LexicalUninitialized, state)
}

// importWrite associates imported slots with their authoritative declaration positions.
func (b *builder) importWrite(node *sitter.Node, state walkState) {
	start, end := position(node, false), position(node, true)
	for _, imported := range b.imports {
		declaration := basetypes.LexicalPosition{Line: imported.StartLine, Column: imported.StartCol}
		if imported.LocalName == "" || shared.Before(declaration, start) || !shared.Before(declaration, end) {
			continue
		}
		index, exists := b.Binding(b.targetScope(state.scope, imported.LocalName), imported.LocalName)
		if !exists {
			continue
		}
		b.writes[index]++
		at, status := end, basetypes.LexicalBound
		if b.Snapshot.Bindings[index].ScopeID != state.scope {
			at = b.Snapshot.Scopes[b.Snapshot.Bindings[index].ScopeID-1].Start
			status = basetypes.LexicalUnknown
		}
		b.AddEvent(index, basetypes.LexicalBindingEvent{At: at, State: status, Kind: basetypes.LexicalImport, Declaration: declaration})
		b.joins(index, state.joins)
	}
}

// dynamic marks a lookup environment as affected by unresolved runtime namespace operations.
func (b *builder) dynamic(scope int, reason string) {
	b.Snapshot.Scopes[scope-1].Dynamic = true
	b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, reason)
}

// dynamicWrite prevents builtin/global dictionary mutations from yielding exact builtin calls.
func (b *builder) dynamicWrite(node *sitter.Node, scope int) {
	left := node.ChildByFieldName("left")
	if node.Type() == "delete_statement" {
		children(node, func(child *sitter.Node) {
			if b.namespaceTarget(child) {
				b.dynamic(1, "runtime Python namespace mutation")
			}
		})
		return
	}
	if b.namespaceTarget(left) {
		b.dynamic(1, "runtime Python namespace mutation")
	}
}

// namespaceTarget recognizes actual write targets rather than strings mentioning namespace APIs.
func (b *builder) namespaceTarget(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	object := node.ChildByFieldName("object")
	if object == nil {
		object = node.ChildByFieldName("value")
	}
	if object != nil && object.Type() == "identifier" {
		for _, imported := range b.imports {
			if imported.ImportPath == "builtins" && imported.LocalName == object.Content(b.src) {
				return true
			}
		}
	}
	if object != nil && object.Type() == "call" {
		fn := object.ChildByFieldName("function")
		if fn != nil && (fn.Content(b.src) == "globals" || fn.Content(b.src) == "locals") {
			return true
		}
	}
	return false
}

// dynamicAnnotation preserves uncertainty where annotation evaluation requires runtime-version evidence.
func (b *builder) dynamicAnnotation(node *sitter.Node, parent int) {
	id := b.AddScope(parent, basetypes.LexicalBlock, position(node, false), position(node, true))
	b.dynamic(id, "version-sensitive Python annotation scope")
}

// conditionalArm prevents a write in one arm from becoming a definite write in its sibling.
func conditionalArm(node *sitter.Node) bool {
	if node.Type() != "block" || node.Parent() == nil {
		return false
	}
	parent := node.Parent()
	return conditional(parent) || parent.Type() == "elif_clause" || parent.Type() == "else_clause" || parent.Type() == "except_clause" || parent.Type() == "case_clause"
}
