package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// assignment traverses the old initializer environment before recording a new value version.
func (b *builder) assignment(node *tsitter.Node, scope int) {
	left, right := node.ChildByFieldName("left"), node.ChildByFieldName("right")
	b.visit(right, scope)
	if variable(left) == nil {
		b.visit(left, scope)
		return
	}
	b.write(left, right, node, scope)
}

// write retains an existing slot identity while recording the current syntax-proven value type.
func (b *builder) write(name, value, statement *tsitter.Node, scope int) {
	key := b.text(name)
	previous := b.lookup(key, "", name)
	declaration := position(name, false)
	if previous.Binding.Declaration.Line > 0 {
		declaration = previous.Binding.Declaration
	}
	at := position(statement, true)
	typeName := b.valueType(value)
	fact := basetypes.LexicalBindingFact{Name: key, Kind: basetypes.LexicalVariable, ScopeID: scope, Declaration: declaration, VisibleFrom: at, InitializedAt: &at, Ordered: true, TypeName: typeName, Stable: true}
	if previous.Binding.Name != "" {
		for i := range b.Snapshot.Bindings {
			binding := &b.Snapshot.Bindings[i]
			if binding.Name == key && binding.Declaration == declaration {
				binding.Stable = false
				binding.CallableDeclaration = nil
			}
		}
		fact.Stable = false
	}
	if value != nil && (value.Type() == "anonymous_function" || value.Type() == "arrow_function") && fact.Stable {
		start := position(value, false)
		fact.CallableDeclaration = &start
	}
	b.add(fact)
}

// valueType extracts only syntax-proven receiver evidence; graph inference belongs to consumers.
func (b *builder) valueType(value *tsitter.Node) string {
	if value == nil {
		return ""
	}
	switch value.Type() {
	case "object_creation_expression":
		for i := 0; i < int(value.NamedChildCount()); i++ {
			child := value.NamedChild(i)
			if child.Type() == "name" || child.Type() == "qualified_name" {
				return b.text(child)
			}
		}
	case "variable_name":
		return b.lookup(b.text(value), "", value).Binding.TypeName
	case "parenthesized_expression":
		return b.valueType(value.NamedChild(0))
	case phpFunctionCallExpression:
		function := value.ChildByFieldName(phpFunctionField)
		if function == nil {
			return ""
		}
		selected := b.lookup(strings.ToLower(b.text(function)), basetypes.LexicalNamespaceFunction, function)
		if selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalFunction {
			return b.returnTypes[selected.Binding.Declaration]
		}
	}
	return ""
}

// global redirects explicit local names to the shared file variable environment.
func (b *builder) global(node *tsitter.Node, scope int) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		name := node.NamedChild(i)
		if variable(name) == nil {
			b.boundary(scope, "dynamic PHP global name")
			continue
		}
		b.Snapshot.Redirects = append(b.Snapshot.Redirects, basetypes.LexicalRedirectFact{Name: b.text(name), ScopeID: scope, TargetScopeID: 1})
	}
}

// static keeps persistent runtime state unknown even when a source initializer exists.
func (b *builder) static(node *tsitter.Node, scope int) {
	name := variable(node.ChildByFieldName("name"))
	if name == nil {
		return
	}
	at := position(node, true)
	b.add(basetypes.LexicalBindingFact{Name: b.text(name), Kind: basetypes.LexicalVariable, ScopeID: scope, Declaration: position(name, false), VisibleFrom: at, Ordered: true})
}

// captures copies by-value evidence at creation and refuses fixed types for reference captures.
func (b *builder) captures(node *tsitter.Node, parent, own int) {
	if node.Type() == "arrow_function" {
		b.arrowCaptures(node.ChildByFieldName("body"), node, own)
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		clause := node.NamedChild(i)
		if clause.Type() != "anonymous_function_use_clause" {
			continue
		}
		for j := 0; j < int(clause.NamedChildCount()); j++ {
			child := clause.NamedChild(j)
			name := variable(child)
			if name != nil {
				b.capture(name, node, own, child.Type() != "by_ref")
			}
		}
	}
}

// capture projects a query-selected outer slot rather than selecting an AST declaration by name.
func (b *builder) capture(name, creation *tsitter.Node, own int, byValue bool) {
	lookup := b.lookup(b.text(name), "", creation)
	fact := lookup.Binding
	if fact.Name == "" {
		fact = basetypes.LexicalBindingFact{Name: b.text(name), Kind: basetypes.LexicalVariable, Declaration: position(name, false)}
	}
	fact.ScopeID = own
	fact.VisibleFrom = b.Snapshot.Scopes[own-1].Start
	fact.Ordered = false
	fact.Stable = true
	if !byValue || lookup.State != basetypes.LexicalBound {
		fact.InitializedAt = nil
		fact.TypeName = ""
		fact.CallableDeclaration = nil
	} else {
		at := fact.VisibleFrom
		fact.InitializedAt = &at
	}
	b.add(fact)
}

// arrowCaptures walks references while excluding parameters and assignment-local slots.
func (b *builder) arrowCaptures(node, creation *tsitter.Node, own int) {
	if node == nil {
		return
	}
	if node.Type() == "function_definition" || node.Type() == "anonymous_function" {
		return
	}
	if node.Type() == "variable_name" {
		if nestedArrowParameter(node, creation, b.source) {
			return
		}
		if parent := node.Parent(); parent != nil && parent.Type() == "assignment_expression" {
			left := parent.ChildByFieldName("left")
			if left != nil && left.Equal(node) {
				return
			}
		}
		for _, fact := range b.Snapshot.Bindings {
			if fact.ScopeID == own && fact.Name == b.text(node) {
				return
			}
		}
		if strings.HasPrefix(b.text(node), "$_") || b.text(node) == "$this" {
			return
		}
		b.capture(node, creation, own, true)
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.arrowCaptures(node.NamedChild(i), creation, own)
	}
}

// nestedArrowParameter excludes references owned by a nested arrow's own parameter list.
func nestedArrowParameter(site, creation *tsitter.Node, source []byte) bool {
	for owner := site.Parent(); owner != nil && !owner.Equal(creation); owner = owner.Parent() {
		if owner.Type() != "arrow_function" {
			continue
		}
		if arrowParameterNamed(owner.ChildByFieldName("parameters"), site.Content(source), source) {
			return true
		}
	}
	return false
}

// arrowParameterNamed compares only producer declaration syntax for the nested parameter environment.
func arrowParameterNamed(parameters *tsitter.Node, name string, source []byte) bool {
	if parameters == nil {
		return false
	}
	for index := 0; index < int(parameters.NamedChildCount()); index++ {
		parameter := variable(parameters.NamedChild(index).ChildByFieldName("name"))
		if parameter != nil && parameter.Content(source) == name {
			return true
		}
	}
	return false
}
