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
	case "identifier", "self":
		b.importBinding(node, scope, strings.TrimSuffix(prefix+b.text(node), "::self"))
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
