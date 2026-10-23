package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// container separates imported names from source declarations in each namespace body.
func (b *builder) container(node *tsitter.Node, parent int) {
	count := int(node.NamedChildCount())
	for i := 0; i < count; i++ {
		if child := node.NamedChild(i); child.Type() == "file_scoped_namespace_declaration" {
			outer := b.containerImports(node, parent, [2]int{0, i})
			for j := 0; j < i; j++ {
				b.visit(node.NamedChild(j), outer)
			}
			namespace := b.AddScope(outer, basetypes.LexicalPackage, position(child, false), position(node, true))
			b.namespacePaths[namespace] = b.qualifiedNamespace(parent, child)
			b.segment(node, namespace, [2]int{i + 1, count})
			return
		}
	}
	b.segment(node, parent, [2]int{0, count})
}

// segment visits one contiguous namespace body with its own import environment.
func (b *builder) segment(node *tsitter.Node, parent int, span [2]int) {
	scope := b.containerImports(node, parent, span)
	for i := span[0]; i < span[1]; i++ {
		b.visit(node.NamedChild(i), scope)
	}
}

// containerImports puts explicit aliases above namespace-import uncertainty.
func (b *builder) containerImports(node *tsitter.Node, parent int, span [2]int) int {
	start, end := b.Snapshot.Scopes[parent-1].Start, b.Snapshot.Scopes[parent-1].End
	if span[0] > 0 && span[0] < span[1] {
		start = position(node.NamedChild(span[0]), false)
	}
	fallback := b.AddScope(parent, basetypes.LexicalBlock, start, end)
	imports := b.AddScope(fallback, basetypes.LexicalBlock, start, end)
	for i := span[0]; i < span[1]; i++ {
		child := node.NamedChild(i)
		if child.Type() == "using_directive" {
			b.importDirective(child, imports)
		}
	}
	declarations := b.AddScope(imports, basetypes.LexicalBlock, start, end)
	b.declarationSpaces[declarations] = b.namespacePath(parent)
	return declarations
}

// importDirective reserves aliases and preserves uncertainty for namespace imports.
func (b *builder) importDirective(node *tsitter.Node, scope int) {
	raw := strings.Fields(b.text(node))
	if len(raw) > 0 && raw[0] == "global" {
		b.Incomplete("unsupported C# global using environment")
		return
	}
	name := node.ChildByFieldName("name")
	if name == nil {
		parent := b.Snapshot.Scopes[scope-1].ParentID
		b.Snapshot.Scopes[parent-1].Dynamic = true
		b.namespaceImport(node, scope, raw)
		return
	}
	target := ""
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if !child.Equal(name) {
			target = b.text(child)
		}
	}
	for _, namespace := range []string{"", basetypes.LexicalNamespaceType} {
		b.bind(name, scope, bindingSpec{kind: basetypes.LexicalImport, namespace: namespace, typeName: target, ready: true})
	}
}

// namespaceImport retains the using environment without declaring any imported type.
func (b *builder) namespaceImport(node *tsitter.Node, scope int, words []string) {
	if node.NamedChildCount() == 0 {
		return
	}
	target := node.NamedChild(int(node.NamedChildCount()) - 1)
	path := b.text(target)
	name := path
	if len(words) > 1 && words[1] == "static" {
		name = "static " + path
	}
	start := b.Snapshot.Scopes[scope-1].Start
	b.AddBinding(basetypes.LexicalBindingFact{Name: name, Namespace: basetypes.LexicalNamespaceType, ScopeID: scope, Kind: basetypes.LexicalImport, Declaration: position(target, false), VisibleFrom: start, InitializedAt: &start, TypeName: path, Stable: true})
}
