package jsts

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// walk adapts common JS/TS syntax into runtime value bindings and scope parents.
func (b *lexicalBuilder) walk(node *sitter.Node, state lexicalWalk) {
	if node == nil {
		return
	}
	if CallableSyntax(node) {
		b.callable(node, state)
		return
	}
	switch node.Type() {
	case "interface_declaration", "type_alias_declaration", "type_annotation", "type_parameters", "type_arguments":
		return
	case "class", "class_declaration":
		b.class(node, state)
		return
	case "import_statement":
		b.imports(node, state.scope)
		return
	case "statement_block", "switch_body", "for_statement", "for_in_statement", "for_of_statement", "catch_clause", "with_statement":
		state.scope = b.AddScope(state.scope, basetypes.LexicalBlock, lexicalPosition(node, false), lexicalPosition(node, true))
	case "internal_module":
		if name := node.ChildByFieldName("name"); name != nil {
			initialized := lexicalPosition(node, true)
			b.slot(name, state.scope, basetypes.LexicalType, &initialized)
		}
		state.scope = b.AddScope(state.scope, basetypes.LexicalBlock, lexicalPosition(node, false), lexicalPosition(node, true))
	case "enum_declaration":
		if name := node.ChildByFieldName("name"); name != nil {
			initialized := lexicalPosition(node, true)
			b.slot(name, state.scope, basetypes.LexicalType, &initialized)
		}
	}
	if node.Type() == "with_statement" {
		b.dynamic(state.scope, "dynamic JavaScript with environment")
	}
	if node.Type() == "catch_clause" {
		b.parameter(node.ChildByFieldName("parameter"), state.scope)
	}
	if node.Type() == "for_in_statement" || node.Type() == "for_of_statement" {
		b.iteration(node, state)
	}
	if lexicalConditional(node, b.src) || lexicalArm(node, b.src) {
		state.joins = append(append([]*sitter.Node(nil), state.joins...), node)
	}
	if node.Type() == "variable_declarator" {
		b.declaration(node, state)
	}
	lexicalChildren(node, func(child *sitter.Node) { b.walk(child, state) })
	if node.Type() == "assignment_expression" || node.Type() == "augmented_assignment_expression" || node.Type() == "update_expression" {
		b.assignments = append(b.assignments, lexicalAssignment{node: node, state: state})
	}
	if node.Type() == "unary_expression" && node.ChildCount() > 0 && node.Child(0).Type() == "delete" {
		b.assignments = append(b.assignments, lexicalAssignment{node: node, state: state})
	}
	if node.Type() == "call_expression" {
		if fn := node.ChildByFieldName("function"); fn != nil && fn.Type() == "identifier" && fn.Content(b.src) == "eval" {
			b.evals = append(b.evals, lexicalAssignment{node: node, state: state})
		}
	}
}

// lexicalConditional marks control-flow joins that do not prove a write occurred.
func lexicalConditional(node *sitter.Node, src []byte) bool {
	switch node.Type() {
	case "if_statement", "for_statement", "for_in_statement", "while_statement", "do_statement", "switch_statement", "try_statement", "ternary_expression":
		return true
	case "binary_expression":
		operator := node.ChildByFieldName("operator")
		return operator != nil && (operator.Content(src) == "&&" || operator.Content(src) == "||" || operator.Content(src) == "??")
	default:
		return false
	}
}

// declaration keeps var initialization distinct from lexical TDZ and function-valued writes.
func (b *lexicalBuilder) declaration(node *sitter.Node, state lexicalWalk) {
	parent := node.Parent()
	if parent == nil {
		return
	}
	scope, initialized := state.scope, lexicalPosition(node, true)
	variable := parent.Type() == "variable_declaration"
	if variable {
		scope = state.variable
		initialized = b.Snapshot.Scopes[scope-1].Start
	}
	for _, name := range BindingIdentifiers(node.ChildByFieldName("name")) {
		targetScope := scope
		if variable && node.ChildByFieldName("value") == nil {
			targetScope = b.parameterScope(scope, name.Content(b.src))
		}
		index := b.slot(name, targetScope, basetypes.LexicalVariable, &initialized)
		if variable && targetScope == 1 {
			b.globalSlots[name.Content(b.src)] = index
		}
		if typ := node.ChildByFieldName("type"); typ != nil {
			b.Snapshot.Bindings[index].TypeName = typ.Content(b.src)
		}
		if value := node.ChildByFieldName("value"); value != nil && value.Type() == "new_expression" && b.Snapshot.Bindings[index].TypeName == "" {
			if constructor := value.ChildByFieldName("constructor"); constructor != nil {
				b.Snapshot.Bindings[index].TypeName = constructor.Content(b.src)
				b.constructors = append(b.constructors, lexicalConstructor{binding: index, constructor: constructor})
			}
		}
		value := node.ChildByFieldName("value")
		if value == nil {
			continue
		}
		kind := basetypes.LexicalVariable
		if CallableSyntax(value) {
			kind = basetypes.LexicalFunction
		}
		if b.importDeclaration(name, parent) {
			kind = basetypes.LexicalImport
		}
		b.event(index, node, kind, state)
		if kind == basetypes.LexicalImport && strings.HasPrefix(strings.TrimSpace(parent.Content(b.src)), "const ") && len(state.joins) == 0 {
			b.Snapshot.Bindings[index].Kind = kind
			b.Snapshot.Bindings[index].Stable = true
		}
	}
}

// iteration leaves lexical loop variables uninitialized while evaluating the RHS.
func (b *lexicalBuilder) iteration(node *sitter.Node, state lexicalWalk) {
	left, body := node.ChildByFieldName("left"), node.ChildByFieldName("body")
	if left == nil || body == nil {
		return
	}
	kind := ""
	for i := 0; i < int(node.ChildCount()); i++ {
		if token := node.Child(i).Type(); token == "var" || token == "let" || token == "const" {
			kind = token
		}
	}
	if kind == "" {
		state.joins = append(append([]*sitter.Node(nil), state.joins...), node)
		b.assignments = append(b.assignments, lexicalAssignment{node: node, state: state})
		return
	}
	scope, initialized := state.scope, lexicalPosition(body, false)
	if kind == "var" {
		scope = state.variable
		initialized = b.Snapshot.Scopes[scope-1].Start
	}
	for _, name := range BindingIdentifiers(left) {
		index := b.slot(name, scope, basetypes.LexicalVariable, &initialized)
		if kind == "var" && scope == 1 {
			b.globalSlots[name.Content(b.src)] = index
		}
	}
	state.joins = append(append([]*sitter.Node(nil), state.joins...), node)
	b.assignments = append(b.assignments, lexicalAssignment{node: node, state: state})
}

// event records a value write followed by conservative control-flow joins.
func (b *lexicalBuilder) event(index int, node *sitter.Node, kind string, state lexicalWalk) {
	at := lexicalPosition(node, true)
	if node.Type() == "for_in_statement" || node.Type() == "for_of_statement" {
		at = lexicalPosition(node.ChildByFieldName("body"), false)
	}
	event := basetypes.LexicalBindingEvent{At: at, State: basetypes.LexicalBound, Kind: kind}
	value := node.ChildByFieldName(bindingValue)
	if value == nil {
		value = node.ChildByFieldName(bindingRight)
	}
	if value != nil && CallableSyntax(value) {
		event.CallableDeclaration = lexicalPosition(value, false)
	}
	b.AddEvent(index, event)
	for _, join := range state.joins {
		b.AddEvent(index, basetypes.LexicalBindingEvent{At: lexicalPosition(join, true), State: basetypes.LexicalUnknown})
	}
}

// assignment invalidates only the selected lexical slot, never a same-name sibling binding.
func (b *lexicalBuilder) assignment(node *sitter.Node, state lexicalWalk) {
	left := node.ChildByFieldName("left")
	if left == nil {
		left = node.ChildByFieldName("argument")
	}
	for _, name := range BindingIdentifiers(left) {
		b.assignmentName(name, node, state)
	}
	b.globalMemberWrite(left, node, state)
}

// assignmentName records deferred captured writes without inventing their execution time.
func (b *lexicalBuilder) assignmentName(name, node *sitter.Node, state lexicalWalk) {
	deferred := false
	for scope := state.scope; scope != 0; scope = b.lookupParent(scope) {
		if index, exists := b.Binding(scope, name.Content(b.src)); exists {
			b.bindingWrite(index, node, state, deferred)
			return
		}
		deferred = deferred || b.Snapshot.Scopes[scope-1].Deferred
	}
	b.externalWrite(name.Content(b.src), node, state, deferred)
}

// imports records only runtime import names; type-only imports do not occupy value lookup.
func (b *lexicalBuilder) imports(node *sitter.Node, scope int) {
	if strings.HasPrefix(strings.TrimSpace(node.Content(b.src)), "import type ") {
		return
	}
	var visit func(*sitter.Node)
	visit = func(current *sitter.Node) {
		switch current.Type() {
		case "import_require_clause":
			lexicalChildren(current, func(child *sitter.Node) {
				if child.Type() == "identifier" {
					b.importName(child, scope)
				}
			})
			return
		case "import_specifier":
			if strings.HasPrefix(strings.TrimSpace(current.Content(b.src)), "type ") {
				return
			}
			name := current.ChildByFieldName("alias")
			if name == nil {
				name = current.ChildByFieldName("name")
			}
			b.importName(name, scope)
			return
		case "namespace_import":
			lexicalChildren(current, func(child *sitter.Node) {
				if child.Type() == "identifier" {
					b.importName(child, scope)
				}
			})
			return
		case "import_clause":
			lexicalChildren(current, func(child *sitter.Node) {
				if child.Type() == "identifier" {
					b.importName(child, scope)
				} else {
					visit(child)
				}
			})
			return
		}
		lexicalChildren(current, visit)
	}
	visit(node)
}

// importName marks the immutable import slot as initialized before module execution.
func (b *lexicalBuilder) importName(name *sitter.Node, scope int) {
	if name == nil {
		return
	}
	start := b.Snapshot.Scopes[scope-1].Start
	index := b.slot(name, scope, basetypes.LexicalImport, &start)
	b.Snapshot.Bindings[index].Stable = true
}

// importDeclaration uses parser-owned import evidence for CommonJS value declarations.
func (b *lexicalBuilder) importDeclaration(name, statement *sitter.Node) bool {
	for _, imported := range b.importFacts {
		if imported.LocalName != name.Content(b.src) {
			continue
		}
		at := basetypes.LexicalPosition{Line: imported.StartLine, Column: imported.StartCol}
		start, end := lexicalPosition(statement, false), lexicalPosition(statement, true)
		if at.Line >= start.Line && at.Line <= end.Line {
			return true
		}
	}
	return false
}

// lexicalArm ends branch-local write certainty before entering another control-flow arm.
func lexicalArm(node *sitter.Node, src []byte) bool {
	if node.Type() == "switch_case" || node.Type() == "switch_default" {
		return true
	}
	return node.Type() == "statement_block" && node.Parent() != nil && (lexicalConditional(node.Parent(), src) || node.Parent().Type() == "catch_clause" || node.Parent().Type() == "else_clause")
}

// parameterScope preserves the parameter value when var repeats its name without a new initializer.
func (b *lexicalBuilder) parameterScope(scope int, name string) int {
	parent := b.Snapshot.Scopes[scope-1].ParentID
	if parent == 0 || b.Snapshot.Scopes[parent-1].Kind != basetypes.LexicalFunction {
		return scope
	}
	if index, exists := b.Binding(parent, name); exists && b.Snapshot.Bindings[index].Kind == basetypes.LexicalParameter {
		return parent
	}
	return scope
}
