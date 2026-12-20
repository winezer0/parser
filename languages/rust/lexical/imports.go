package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

// sharedIndex uses the canonical query for assignments and never introduces a second selector.
func sharedIndex(snapshot *basetypes.LexicalSnapshot) (*shared.Index, error) {
	return shared.New(snapshot)
}

// use expands syntax groups while retaining unknown imported item categories in each namespace.
func (b *builder) use(node *tsitter.Node, scope int) {
	b.useTree(node.ChildByFieldName("argument"), scope, "")
}

// useTree follows the grammar's exact leaf tokens, including explicit renames.
func (b *builder) useTree(node *tsitter.Node, scope int, prefix string) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "use_list":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			b.useTree(node.NamedChild(i), scope, prefix)
		}
	case "scoped_use_list":
		path := b.text(node.ChildByFieldName("path"))
		b.useTree(node.ChildByFieldName("list"), scope, prefix+path+"::")
	case "use_wildcard":
		b.boundary(scope, "unresolved Rust glob import")
	case "use_as_clause":
		path, alias := node.ChildByFieldName("path"), node.ChildByFieldName("alias")
		b.importBinding(alias, scope, prefix+b.text(path))
	case "scoped_identifier", "scoped_type_identifier":
		b.importBinding(node.ChildByFieldName("name"), scope, prefix+b.text(node))
	case "self":
		path := strings.TrimSuffix(prefix+b.text(node), "::self")
		localName := path
		if separator := strings.LastIndex(localName, "::"); separator >= 0 {
			localName = localName[separator+2:]
		}
		if localName == "" {
			b.boundary(scope, "unresolved Rust self import path")
			return
		}
		b.moduleImportBinding(node, localName, scope, path)
	case "identifier":
		b.importBinding(node, scope, prefix+b.text(node))
	default:
		b.boundary(scope, "unsupported Rust use syntax")
	}
}

// importBinding records possible namespaces without deciding the imported item's semantics.
func (b *builder) importBinding(name *tsitter.Node, scope int, path string) {
	if name == nil || b.text(name) == "_" {
		return
	}
	for _, namespace := range []string{"", basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceMacro} {
		b.bind(name, scope, bindingSpec{kind: basetypes.LexicalImport, namespace: namespace, typeName: path, initialized: true, stable: true})
	}
}

// moduleImportBinding keeps a `self` use-tree leaf in module namespaces and
// binds it under the parent module's name, never as a value named `self`.
func (b *builder) moduleImportBinding(token *tsitter.Node, localName string, scope int, path string) {
	if token == nil || localName == "" || b.text(token) == "_" {
		return
	}
	for _, namespace := range []string{basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceMacro} {
		b.bind(token, scope, bindingSpec{kind: basetypes.LexicalImport, namespace: namespace, typeName: path, localName: localName, initialized: true, stable: true})
	}
}
