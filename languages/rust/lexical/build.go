// Package lexical produces Rust source-local name facts without graph resolution.
package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type builder struct {
	*shared.Builder
	source  []byte
	items   map[int][]basetypes.LexicalBindingFact
	modules map[int]int
}

// Build records syntax-proven Rust declarations and explicit uncertainty boundaries.
func Build(root *tsitter.Node, source []byte) *basetypes.LexicalSnapshot {
	start, end := basetypes.LexicalPosition{Line: 1, Column: 1}, basetypes.LexicalPosition{Line: 1, Column: 2}
	if root != nil && root.EndByte() > 0 {
		end = position(root, true)
	}
	b := &builder{Builder: shared.NewBuilder(start, end), source: source, items: make(map[int][]basetypes.LexicalBindingFact), modules: map[int]int{1: 1}}
	if root == nil || root.HasError() {
		b.Incomplete("incomplete Rust syntax")
		return b.Snapshot
	}
	b.contextualPaths(1)
	b.container(root, 1)
	return b.Snapshot
}

// position adapts tree-sitter coordinates at the language boundary.
func position(node *tsitter.Node, end bool) basetypes.LexicalPosition {
	p := node.StartPoint()
	if end {
		p = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// text returns exact source syntax without interpreting names.
func (b *builder) text(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Content(b.source)
}

// scope creates a physically contained source environment.
func (b *builder) scope(node *tsitter.Node, parent int, kind string) int {
	id := b.AddScope(parent, kind, position(node, false), position(node, true))
	b.modules[id] = b.modules[parent]
	return id
}

// container predeclares items before traversing sequential local statements.
func (b *builder) container(node *tsitter.Node, scope int) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.item(node.NamedChild(i), scope)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.visit(node.NamedChild(i), scope)
	}
}

// children traverses expressions while visit owns declaration environments.
func (b *builder) children(node *tsitter.Node, scope int) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.visit(node.NamedChild(i), scope)
	}
}

// visit records supported boundaries and delegates source-specific environments.
func (b *builder) visit(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "function_item", "function_signature_item":
		b.callable(node, scope, false)
	case "closure_expression", callsyntax.RustAsyncBlock:
		b.callable(node, scope, true)
	case "block":
		b.container(node, b.scope(node, scope, basetypes.LexicalBlock))
	case "let_declaration":
		b.let(node, scope)
	case "mod_item":
		b.module(node, scope)
	case "impl_item", "trait_item", "struct_item", "enum_item", "union_item":
		b.typeBody(node, scope)
	case "use_declaration", "macro_definition":
		return
	case "macro_invocation":
		b.macro(node, scope)
	case "if_expression", "while_expression":
		b.conditional(node, scope)
	case "for_expression":
		b.forLoop(node, scope)
	case "match_arm":
		b.matchArm(node, scope)
	case "type_item", "const_item", "static_item":
		b.visit(node.ChildByFieldName("value"), scope)
	case "assignment_expression", "compound_assignment_expr":
		b.assignment(node, scope)
	default:
		b.children(node, scope)
	}
}

// macro confines expression expansion to its own environment; statement expansion may add items.
func (b *builder) macro(node *tsitter.Node, scope int) {
	parent := node.Parent()
	if parent != nil && (parent.Type() == "expression_statement" || parent.Type() == "source_file" || parent.Type() == "declaration_list") {
		b.boundary(scope, "unexpanded Rust statement macro")
		return
	}
	b.boundary(b.scope(node, scope, basetypes.LexicalControl), "unexpanded Rust expression macro")
}

// boundary marks a known lookup environment that expansion or imports may alter.
func (b *builder) boundary(scope int, message string) {
	b.Snapshot.Scopes[scope-1].Dynamic = true
	b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, message)
}

// module keeps nested modules independent from surrounding unqualified names.
func (b *builder) module(node *tsitter.Node, parent int) {
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	own := b.scope(body, parent, basetypes.LexicalPackage)
	zero := 0
	b.Snapshot.Scopes[own-1].LookupParentID = &zero
	b.modules[own] = own
	b.contextualPaths(own)
	b.container(body, own)
}

// contextualPaths records reserved module roots separately from value identifiers.
func (b *builder) contextualPaths(scope int) {
	for _, name := range []string{"crate", "self", "super"} {
		at := b.Snapshot.Scopes[scope-1].Start
		fact := basetypes.LexicalBindingFact{Name: name, Namespace: basetypes.LexicalNamespaceType, ScopeID: scope, Kind: basetypes.LexicalType, VisibleFrom: at, InitializedAt: &at, TypeName: name, Stable: true, Implicit: true}
		b.Snapshot.Bindings = append(b.Snapshot.Bindings, fact)
		b.items[scope] = append(b.items[scope], fact)
	}
}
