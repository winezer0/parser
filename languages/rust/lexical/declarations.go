package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callsyntax"
	"github.com/winezer0/parser/tsitter"
)

type bindingSpec struct {
	kind, namespace, typeName    string
	localName                    string
	visible                      basetypes.LexicalPosition
	initialized, ordered, stable bool
	callableDeclaration          *basetypes.LexicalPosition
}

// bind appends ordered declarations so repeated let names retain their own token.
func (b *builder) bind(name *tsitter.Node, scope int, spec bindingSpec) {
	if name == nil || b.text(name) == "_" {
		return
	}
	visible := spec.visible
	if visible.Line == 0 {
		visible = b.Snapshot.Scopes[scope-1].Start
	}
	bindingName := spec.localName
	if bindingName == "" {
		bindingName = b.text(name)
	}
	fact := basetypes.LexicalBindingFact{Name: bindingName, Namespace: spec.namespace, ScopeID: scope, Kind: spec.kind, Declaration: position(name, false), VisibleFrom: visible, TypeName: spec.typeName, Stable: spec.stable, Ordered: spec.ordered}
	fact.CallableDeclaration = spec.callableDeclaration
	if spec.initialized {
		at := visible
		fact.InitializedAt = &at
	}
	if !spec.initialized && spec.kind == basetypes.LexicalVariable {
		at := b.Snapshot.Scopes[scope-1].End
		fact.InitializedAt = &at
	}
	if spec.kind == basetypes.LexicalFunction {
		at := visible
		fact.CallableAt = &at
	}
	b.Snapshot.Bindings = append(b.Snapshot.Bindings, fact)
	if !spec.ordered {
		b.items[scope] = append(b.items[scope], fact)
	}
}

// item assigns item declarations to their Rust namespaces before local traversal.
func (b *builder) item(node *tsitter.Node, scope int) {
	name := node.ChildByFieldName("name")
	spec := bindingSpec{initialized: true, stable: true}
	switch node.Type() {
	case "function_item", "function_signature_item":
		spec.kind = basetypes.LexicalFunction
	case "const_item", "static_item", "enum_variant":
		spec.kind = basetypes.LexicalConstant
		spec.typeName = b.text(node.ChildByFieldName("type"))
	case "struct_item", "enum_item", "union_item", "trait_item", "type_item", "mod_item":
		spec.kind, spec.namespace = basetypes.LexicalType, basetypes.LexicalNamespaceType
		if node.Type() != "type_item" {
			spec.typeName = b.text(name)
		}
	case "macro_definition":
		spec.kind, spec.namespace = basetypes.LexicalFunction, basetypes.LexicalNamespaceMacro
		spec.initialized, spec.ordered, spec.visible = false, true, position(node, true)
	case "use_declaration":
		b.use(node, scope)
		return
	default:
		return
	}
	b.bind(name, scope, spec)
	if node.Type() == "struct_item" && (node.ChildByFieldName("body") == nil || node.ChildByFieldName("body").Type() == "ordered_field_declaration_list") {
		spec.kind, spec.namespace = basetypes.LexicalFunction, ""
		b.bind(name, scope, spec)
	}
}

// callable isolates named items from outer locals while closures inherit their environment.
func (b *builder) callable(node *tsitter.Node, parent int, closure bool) {
	own := b.scope(node, parent, basetypes.LexicalFunction)
	if !closure {
		b.itemEnvironment(parent, own)
	}
	if closure {
		b.Snapshot.Scopes[own-1].Deferred = true
	}
	params := node.ChildByFieldName("parameters")
	if params != nil {
		b.parameters(params, own)
	}
	b.generics(node.ChildByFieldName("type_parameters"), own)
	b.visit(callsyntax.RustCallableBody(node), own)
}

// itemEnvironment copies visible item identities without inheriting local or generic slots.
func (b *builder) itemEnvironment(parent, own int) {
	zero := 0
	b.Snapshot.Scopes[own-1].LookupParentID = &zero
	if b.Snapshot.Scopes[parent-1].Kind == basetypes.LexicalClass {
		for _, binding := range b.Snapshot.Bindings {
			if binding.ScopeID == parent && binding.Namespace == basetypes.LexicalNamespaceType && binding.Ordered {
				binding.ScopeID = own
				binding.VisibleFrom = b.Snapshot.Scopes[own-1].Start
				b.Snapshot.Bindings = append(b.Snapshot.Bindings, binding)
			}
		}
	}
	seen := make(map[string]bool)
	for scope := parent; scope != 0; scope = b.Snapshot.Scopes[scope-1].ParentID {
		b.copyItems(scope, own, seen)
		if scope == b.modules[parent] {
			break
		}
	}
}

// copyItems preserves nearest item occupancy and exact declaration tokens.
func (b *builder) copyItems(scope, own int, seen map[string]bool) {
	for _, item := range b.items[scope] {
		if item.Name == "Self" && b.Snapshot.Scopes[b.Snapshot.Scopes[own-1].ParentID-1].Kind != basetypes.LexicalClass {
			continue
		}
		key := item.Namespace + ":" + item.Name
		if seen[key] {
			continue
		}
		seen[key] = true
		item.ScopeID, item.VisibleFrom = own, b.Snapshot.Scopes[own-1].Start
		b.Snapshot.Bindings = append(b.Snapshot.Bindings, item)
		b.items[own] = append(b.items[own], item)
	}
	if b.Snapshot.Scopes[scope-1].Dynamic {
		b.boundary(own, "inherited Rust expansion/import boundary")
	}
}

// parameters traverses only declared parameter patterns, never type identifiers.
func (b *builder) parameters(params *tsitter.Node, scope int) {
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param.Type() == "self_parameter" {
			b.selfParameter(param, scope)
			continue
		}
		pattern, typeName := param, ""
		if param.Type() == "parameter" {
			pattern, typeName = param.ChildByFieldName("pattern"), b.text(param.ChildByFieldName("type"))
		}
		b.pattern(pattern, scope, bindingSpec{kind: basetypes.LexicalParameter, typeName: typeName, initialized: true, ordered: true, stable: true, visible: position(params, true)})
	}
}

// generics occupy the explicit type namespace without pretending to be concrete types.
func (b *builder) generics(params *tsitter.Node, scope int) {
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param.Type() == "type_parameter" {
			b.bind(param.ChildByFieldName("name"), scope, bindingSpec{kind: basetypes.LexicalType, namespace: basetypes.LexicalNamespaceType, initialized: true, ordered: true, visible: position(params, true)})
		}
	}
}

// typeBody records Self and isolates associated declarations from value locals.
func (b *builder) typeBody(node *tsitter.Node, parent int) {
	own := b.scope(node, parent, basetypes.LexicalClass)
	b.generics(node.ChildByFieldName("type_parameters"), own)
	typeName := b.text(node.ChildByFieldName("name"))
	if node.Type() == "impl_item" {
		typeName = b.text(node.ChildByFieldName("type"))
	}
	at := position(node, false)
	fact := basetypes.LexicalBindingFact{Name: "Self", Namespace: basetypes.LexicalNamespaceType, ScopeID: own, Kind: basetypes.LexicalType, VisibleFrom: at, InitializedAt: &at, TypeName: typeName, Stable: true, Implicit: true}
	b.Snapshot.Bindings = append(b.Snapshot.Bindings, fact)
	b.items[own] = append(b.items[own], fact)
	body := node.ChildByFieldName("body")
	if body != nil {
		b.container(body, own)
	}
}

// selfParameter selects the actual self token and its containing Self type.
func (b *builder) selfParameter(node *tsitter.Node, scope int) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == "self" {
			b.bind(child, scope, bindingSpec{kind: basetypes.LexicalParameter, typeName: "Self", initialized: true, ordered: true, stable: true})
		}
	}
}
