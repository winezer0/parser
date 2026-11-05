package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// enumeration separates scoped members from enumerators introduced into the surrounding ordinary scope.
func (b *builder) enumeration(node *tsitter.Node, parent int) {
	name := node.ChildByFieldName("name")
	if name != nil {
		b.typeDeclaration(node, name, parent)
	}
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	own := parent
	if hasChild(node, "enum_class_specifier") || enumScoped(node) {
		own = b.scope(node, parent, basetypes.LexicalClass)
		if name != nil {
			b.paths[own] = b.qualified(parent, b.text(name))
		}
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		entry := body.NamedChild(i)
		token := entry.ChildByFieldName("name")
		if token == nil {
			continue
		}
		b.visit(entry.ChildByFieldName("value"), own)
		fact := b.fact(declarationInput{owner: entry, declarator: entry, name: token, scope: own, kind: basetypes.LexicalConstant})
		at := fact.VisibleFrom
		fact.InitializedAt = &at
		fact.TypeName = "int"
		b.add(fact)
		b.addQualified(fact, own)
	}
}

// enumScoped reads the grammar's scoped enum keyword without treating ordinary names as classes.
func enumScoped(node *tsitter.Node) bool {
	for i := 0; i < int(node.ChildCount()); i++ {
		if kind := node.Child(i).Type(); kind == "class" || kind == "struct" {
			return true
		}
	}
	return false
}

// structured reserves each structured-binding slot after the complete binding declaration.
func (b *builder) structured(owner, entry, declarator *tsitter.Node, scope int) {
	for i := 0; i < int(declarator.NamedChildCount()); i++ {
		name := declarator.NamedChild(i)
		if name.Type() != "identifier" {
			continue
		}
		fact := b.fact(declarationInput{owner: owner, declarator: declarator, name: name, scope: scope, kind: basetypes.LexicalVariable})
		if value := entry.ChildByFieldName("value"); value != nil {
			at := endPosition(value)
			fact.InitializedAt = &at
		}
		b.add(fact)
	}
	b.visit(entry.ChildByFieldName("value"), scope)
}

// rangeLoop evaluates its iterable in the parent scope before introducing the iteration binding.
func (b *builder) rangeLoop(node *tsitter.Node, parent int) {
	b.visit(node.ChildByFieldName("right"), parent)
	own := b.scope(node, parent, basetypes.LexicalBlock)
	if iterable := node.ChildByFieldName("right"); iterable != nil {
		b.Snapshot.Regions = append(b.Snapshot.Regions, basetypes.LexicalRegionFact{Start: Position(iterable), End: endPosition(iterable), ScopeID: parent})
	}
	declarator := node.ChildByFieldName("declarator")
	if name := DeclaratorIdentifier(declarator); name != nil {
		fact := b.fact(declarationInput{owner: node, declarator: declarator, name: name, scope: own, kind: basetypes.LexicalVariable})
		if body := node.ChildByFieldName("body"); body != nil {
			at := Position(body)
			fact.VisibleFrom = at
			fact.InitializedAt = &at
		}
		b.add(fact)
	}
	b.visit(node.ChildByFieldName("body"), own)
}

const cppTemplateDeclaration = "template_declaration"

// template preserves the declared function name and confines dependent lookup to its own environment.
func (b *builder) template(node *tsitter.Node, parent int) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		declaration := node.NamedChild(i)
		if declaration.Type() != "function_definition" {
			continue
		}
		declarator := declaration.ChildByFieldName("declarator")
		name := DeclaratorIdentifier(declarator)
		if name == nil {
			continue
		}
		fact := b.fact(declarationInput{owner: declaration, entry: declaration, declarator: declarator, name: name, scope: parent, kind: basetypes.LexicalFunction})
		at := fact.VisibleFrom
		fact.InitializedAt = &at
		b.add(fact)
		b.addQualified(fact, parent)
	}
	own := b.scope(node, parent, basetypes.LexicalBlock)
	b.Snapshot.Scopes[own-1].Dynamic = true
	b.children(node, own)
}

// macro records a preprocessor name as an unknown ordinary slot.
func (b *builder) macro(node *tsitter.Node, scope int) {
	name := node.ChildByFieldName("name")
	if name == nil {
		b.Snapshot.Scopes[scope-1].Dynamic = true
		return
	}
	fact := b.fact(declarationInput{owner: node, declarator: node, name: name, scope: scope, kind: basetypes.LexicalUnknown})
	fact.Stable = false
	b.add(fact)
}

// uncertain marks conditional preprocessing and unsupported syntax as explicit lookup boundaries.
func (b *builder) uncertain(node *tsitter.Node, scope int) {
	before := len(b.Snapshot.Bindings)
	b.children(node, scope)
	for i := before; i < len(b.Snapshot.Bindings); i++ {
		b.Snapshot.Bindings[i].Kind = basetypes.LexicalUnknown
		b.Snapshot.Bindings[i].InitializedAt = nil
	}
	b.Snapshot.Scopes[scope-1].Dynamic = true
	b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, "unresolved C++ lookup boundary")
}
