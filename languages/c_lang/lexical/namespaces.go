package lexical

import (
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

// tag separates tag names from ordinary typedef, function, and variable declarations.
func (b *builder) tag(node *tsitter.Node, parent int) {
	if name := node.ChildByFieldName("name"); name != nil {
		b.tagName(node, name, parent)
	}
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	if node.Type() == "enum_specifier" {
		b.enumerators(body, parent)
		return
	}
	own := b.scope(body, parent, basetypes.LexicalClass)
	for i := 0; i < int(body.NamedChildCount()); i++ {
		b.member(body.NamedChild(i), parent, own)
	}
}

// tagName distinguishes a tag reference from a defining or standalone tag declaration.
func (b *builder) tagName(node, name *tsitter.Node, scope int) {
	query, err := shared.New(b.Snapshot)
	if err != nil {
		b.Incomplete("invalid intermediate C lexical facts")
		return
	}
	selected := query.LookupNamespace(b.text(name), basetypes.LexicalNamespaceTag, position(name, false))
	standalone := node.Parent() != nil && node.Parent().Type() == "declaration" && node.Parent().NamedChildCount() == 1
	if node.ChildByFieldName("body") == nil && !standalone && selected.State == basetypes.LexicalBound {
		return
	}
	fact := b.binding(basetypes.LexicalType, basetypes.LexicalNamespaceTag, name, name, scope)
	at := fact.VisibleFrom
	fact.InitializedAt = &at
	fact.TypeName = b.text(name)
	if selected.State == basetypes.LexicalUnknown {
		fact.Kind = basetypes.LexicalUnknown
		fact.InitializedAt = nil
	}
	b.add(fact)
}

// enumerators become ordinary names only after each complete defining enumerator.
func (b *builder) enumerators(body *tsitter.Node, scope int) {
	for i := 0; i < int(body.NamedChildCount()); i++ {
		entry := body.NamedChild(i)
		name := entry.ChildByFieldName("name")
		if name == nil {
			continue
		}
		b.visit(entry.ChildByFieldName("value"), scope)
		fact := b.binding(basetypes.LexicalConstant, "", name, entry, scope)
		at := fact.VisibleFrom
		fact.InitializedAt = &at
		fact.TypeName = "int"
		b.add(fact)
	}
}

// member records each aggregate's own member namespace without moving nested tags into it.
func (b *builder) member(node *tsitter.Node, parent, scope int) {
	if node.Type() != "field_declaration" {
		b.visit(node, parent)
		return
	}
	typeNode := node.ChildByFieldName("type")
	b.visit(typeNode, parent)
	for i := 0; i < int(node.NamedChildCount()); i++ {
		declarator := node.NamedChild(i)
		if declarator.Equal(typeNode) {
			continue
		}
		name := DeclaratorIdentifier(declarator)
		if name == nil {
			continue
		}
		fact := b.binding(basetypes.LexicalVariable, basetypes.LexicalNamespaceMember, name, declarator, scope)
		at := fact.VisibleFrom
		fact.InitializedAt = &at
		fact.TypeName = b.declarationType(node)
		b.add(fact)
	}
}

// label uses the enclosing function's whole label namespace, including forward goto references.
func (b *builder) label(node *tsitter.Node, scope int) {
	name := node.ChildByFieldName("label")
	if name == nil && node.NamedChildCount() > 0 {
		name = node.NamedChild(0)
	}
	if name == nil {
		return
	}
	for scope > 1 && b.Snapshot.Scopes[scope-1].Kind != basetypes.LexicalFunction {
		scope = b.Snapshot.Scopes[scope-1].ParentID
	}
	at := b.Snapshot.Scopes[scope-1].Start
	b.add(basetypes.LexicalBindingFact{Name: b.text(name), Namespace: basetypes.LexicalNamespaceLabel, Kind: basetypes.LexicalLabel, ScopeID: scope, Declaration: position(name, false), VisibleFrom: at, InitializedAt: &at, Stable: true})
}

// macro retains unknown preprocessing occupancy instead of promoting matching source functions.
func (b *builder) macro(node *tsitter.Node, scope int) {
	name := node.ChildByFieldName("name")
	if name == nil {
		b.Incomplete("C macro has no explicit name")
		return
	}
	fact := b.binding(basetypes.LexicalUnknown, "", name, node, scope)
	fact.Stable = false
	b.add(fact)
}

// uncertain retains declarations but marks conditional registration and missing-name lookup as unknown.
func (b *builder) uncertain(node *tsitter.Node, scope int) {
	start := len(b.Snapshot.Bindings)
	b.children(node, scope)
	for i := start; i < len(b.Snapshot.Bindings); i++ {
		b.Snapshot.Bindings[i].Kind = basetypes.LexicalUnknown
		b.Snapshot.Bindings[i].InitializedAt = nil
		b.Snapshot.Bindings[i].Stable = false
	}
	b.Snapshot.Scopes[scope-1].Dynamic = true
	b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, "conditional C preprocessing is unresolved")
}
