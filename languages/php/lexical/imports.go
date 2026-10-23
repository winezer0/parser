package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// use decodes each import clause's own category rather than inferring one category for a group.
func (b *builder) use(node *tsitter.Node, scope int) {
	category := b.text(node.ChildByFieldName("type"))
	prefix := ""
	group := node.ChildByFieldName("body")
	if group != nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child.Type() == "namespace_name" {
				prefix = b.text(child)
			}
		}
		for i := 0; i < int(group.NamedChildCount()); i++ {
			b.useClause(group.NamedChild(i), scope, prefix, category)
		}
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == "namespace_use_clause" {
			b.useClause(child, scope, "", category)
		}
	}
}

// useClause assigns an exact alias token and preserves the imported qualified path.
func (b *builder) useClause(node *tsitter.Node, scope int, prefix, category string) {
	if own := b.text(node.ChildByFieldName("type")); own != "" {
		category = own
	}
	var path *tsitter.Node
	alias := node.ChildByFieldName("alias")
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if alias == nil || !child.Equal(alias) {
			path = child
			break
		}
	}
	if path == nil {
		b.boundary(scope, "unsupported PHP import clause")
		return
	}
	raw := strings.Trim(prefix+"\\"+b.text(path), "\\")
	name := alias
	if name == nil {
		name = path
		for name.NamedChildCount() > 0 {
			name = name.NamedChild(int(name.NamedChildCount()) - 1)
		}
	}
	namespace := basetypes.LexicalNamespaceType
	switch category {
	case "function":
		namespace = basetypes.LexicalNamespaceFunction
	case "const":
		namespace = basetypes.LexicalNamespaceConstant
	}
	key := b.text(name)
	if namespace != basetypes.LexicalNamespaceConstant {
		key, raw = strings.ToLower(key), strings.ToLower(raw)
	}
	at := b.Snapshot.Scopes[scope-1].Start
	b.add(basetypes.LexicalBindingFact{Name: key, Namespace: namespace, Kind: basetypes.LexicalImport, ScopeID: scope, Declaration: position(name, false), VisibleFrom: at, InitializedAt: &at, TypeName: raw, Stable: true})
}
