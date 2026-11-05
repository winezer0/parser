package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// add appends ordered binding versions while retaining the selected variable declaration identity.
func (b *builder) add(fact basetypes.LexicalBindingFact) {
	b.Snapshot.Bindings = append(b.Snapshot.Bindings, fact)
}

// items predeclares unconditional namespace items and imports before callable traversal.
func (b *builder) items(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	if node.Type() == "namespace_definition" {
		b.itemChildren(node.ChildByFieldName("body"), scope)
		return
	}
	if node.Type() == "namespace_use_declaration" {
		b.use(node, scope)
		return
	}
	name := node.ChildByFieldName("name")
	namespace, kind := "", ""
	switch node.Type() {
	case "function_definition":
		namespace, kind = basetypes.LexicalNamespaceFunction, basetypes.LexicalFunction
	case "class_declaration", "interface_declaration", "trait_declaration", "enum_declaration":
		namespace, kind = basetypes.LexicalNamespaceType, basetypes.LexicalType
	case "const_declaration":
		b.constants(node, scope)
		return
	default:
		return
	}
	if name == nil {
		return
	}
	canonical := strings.ToLower(b.text(name))
	if kind == basetypes.LexicalFunction {
		b.returnTypes[position(name, false)] = b.declaredReturnType(node, scope)
	}
	at := b.Snapshot.Scopes[scope-1].Start
	full := strings.ToLower(strings.Trim(b.namespaces[scope]+"\\"+b.text(name), "\\"))
	b.add(basetypes.LexicalBindingFact{Name: canonical, Namespace: namespace, Kind: kind, ScopeID: scope, Declaration: position(name, false), VisibleFrom: at, InitializedAt: &at, Stable: true, TypeName: full})
}

// itemChildren precollects immediate declarations without lifting conditional declarations.
func (b *builder) itemChildren(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.items(node.NamedChild(i), scope)
	}
}

// constants keeps PHP constant spelling case-sensitive and isolated from function names.
func (b *builder) constants(node *tsitter.Node, scope int) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() != "const_element" {
			continue
		}
		name := child.ChildByFieldName("name")
		if name == nil {
			name = child.NamedChild(0)
		}
		if name == nil {
			continue
		}
		at := position(node, true)
		b.add(basetypes.LexicalBindingFact{Name: b.text(name), Namespace: basetypes.LexicalNamespaceConstant, Kind: basetypes.LexicalConstant, ScopeID: scope, Declaration: position(name, false), VisibleFrom: at, InitializedAt: &at, Ordered: true, Stable: true})
	}
}

// class creates the member environment while methods retain namespace item lookup.
func (b *builder) class(node *tsitter.Node, parent int) {
	b.runtimeItem(node, parent)
	own := b.scope(node, parent, basetypes.LexicalClass)
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	b.children(body, own)
}

// callable isolates ordinary functions and installs explicit or implicit closure captures.
func (b *builder) callable(node *tsitter.Node, parent int) {
	b.runtimeItem(node, parent)
	own := b.scope(node, parent, basetypes.LexicalFunction)
	if node.Type() == "anonymous_function" || node.Type() == "arrow_function" {
		start, end := position(node, false), position(node, false)
		end.Column++
		b.Snapshot.Regions = append(b.Snapshot.Regions, basetypes.LexicalRegionFact{Start: start, End: end, ScopeID: parent})
	}
	zero := 0
	b.Snapshot.Scopes[own-1].LookupParentID = &zero
	for _, fact := range b.Snapshot.Bindings {
		if fact.ScopeID == b.environments[parent] && fact.Namespace != "" {
			fact.ScopeID = own
			fact.VisibleFrom = b.Snapshot.Scopes[own-1].Start
			b.add(fact)
		}
	}
	b.superglobals(own)
	b.parameters(node.ChildByFieldName("parameters"), own)
	if node.Type() == "anonymous_function" || node.Type() == "arrow_function" {
		b.captures(node, parent, own)
	}
	b.this(node, parent, own)
	if node.Type() == "arrow_function" {
		b.visit(node.ChildByFieldName("body"), own)
	} else {
		b.children(node.ChildByFieldName("body"), own)
	}
}

// runtimeItem preserves uncertainty for declarations whose registration depends on execution.
func (b *builder) runtimeItem(node *tsitter.Node, parent int) {
	if node.Type() != "function_definition" && node.Type() != "class_declaration" && node.Type() != "interface_declaration" && node.Type() != "trait_declaration" && node.Type() != "enum_declaration" {
		return
	}
	kind := b.Snapshot.Scopes[parent-1].Kind
	if kind == basetypes.LexicalFile || kind == basetypes.LexicalPackage {
		return
	}
	b.Snapshot.Complete = false
	b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, "runtime PHP item registration is not proven")
}

// parameters records every parameter, including untyped and promoted declarations.
func (b *builder) parameters(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		param := node.NamedChild(i)
		name := variable(param.ChildByFieldName("name"))
		if name == nil {
			continue
		}
		at := b.Snapshot.Scopes[scope-1].Start
		b.add(basetypes.LexicalBindingFact{Name: b.text(name), Kind: basetypes.LexicalParameter, ScopeID: scope, Declaration: position(name, false), VisibleFrom: at, InitializedAt: &at, TypeName: b.text(param.ChildByFieldName("type")), Stable: true})
	}
}

// variable projects one explicit variable token without interpreting dynamic names.
func variable(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() == "variable_name" {
		return node
	}
	if node.Type() == "by_ref" {
		return variable(node.NamedChild(0))
	}
	return nil
}

// superglobals records language-provided variable slots without claiming concrete value types.
func (b *builder) superglobals(scope int) {
	at := b.Snapshot.Scopes[scope-1].Start
	for _, name := range []string{"$GLOBALS", "$_SERVER", "$_GET", "$_POST", "$_FILES", "$_COOKIE", "$_SESSION", "$_REQUEST", "$_ENV"} {
		b.add(basetypes.LexicalBindingFact{Name: name, Kind: basetypes.LexicalVariable, ScopeID: scope, VisibleFrom: at, InitializedAt: &at, Implicit: true, Stable: true})
	}
}

// this preserves the lexical class receiver except in static callables.
func (b *builder) this(node *tsitter.Node, parent, scope int) {
	if callableStatic(node) {
		return
	}
	for outer := node.Parent(); outer != nil; outer = outer.Parent() {
		if outer.Type() == "function_definition" || callableStatic(outer) {
			return
		}
		if outer.Type() != "class_declaration" && outer.Type() != "trait_declaration" && outer.Type() != "enum_declaration" && outer.Type() != "anonymous_class" {
			continue
		}
		name := outer.ChildByFieldName("name")
		at := b.Snapshot.Scopes[scope-1].Start
		typeName := strings.ToLower(strings.Trim(b.namespaces[parent]+"\\"+b.text(name), "\\"))
		b.add(basetypes.LexicalBindingFact{Name: "$this", Kind: basetypes.LexicalParameter, ScopeID: scope, VisibleFrom: at, InitializedAt: &at, TypeName: typeName, Implicit: true, Stable: true})
		return
	}
}

// callableStatic recognizes an explicit static callable modifier without relying on a nonexistent field.
func callableStatic(node *tsitter.Node) bool {
	if node.Type() != "method_declaration" && node.Type() != "anonymous_function" && node.Type() != "arrow_function" {
		return false
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		if node.Child(index).Type() == "static_modifier" || node.Child(index).Type() == "static" {
			return true
		}
	}
	return false
}
