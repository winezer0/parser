package lexical

import (
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type usingInput struct {
	node      *tsitter.Node
	scope     int
	path      string
	directive bool
}

// namespace keeps lexical bodies separate while preserving their shared qualified identity.
func (b *builder) namespace(node *tsitter.Node, parent int) {
	name := node.ChildByFieldName("name")
	if name == nil {
		b.uncertain(node, parent)
		return
	}
	path := b.qualified(parent, b.text(name))
	fact := b.fact(declarationInput{owner: node, declarator: name, name: name, scope: parent, kind: basetypes.LexicalImport})
	fact.TypeName = path
	at := fact.VisibleFrom
	fact.InitializedAt = &at
	b.add(fact)
	fact.Namespace = basetypes.LexicalNamespaceType
	b.add(fact)
	own := b.scope(node, parent, basetypes.LexicalPackage)
	b.paths[own] = path
	b.namespaces[path] = append(b.namespaces[path], own)
	b.children(node.ChildByFieldName("body"), own)
}

// namespaceAlias preserves the named namespace path as import evidence in both ordinary and type-only lookup.
func (b *builder) namespaceAlias(node *tsitter.Node, scope int) {
	name := node.ChildByFieldName("name")
	if name == nil || node.NamedChildCount() < 2 {
		b.uncertain(node, scope)
		return
	}
	target := node.NamedChild(int(node.NamedChildCount()) - 1)
	fact := b.fact(declarationInput{owner: node, declarator: node, name: name, scope: scope, kind: basetypes.LexicalImport})
	fact.TypeName = strings.TrimPrefix(b.text(target), "::")
	at := fact.VisibleFrom
	fact.InitializedAt = &at
	b.add(fact)
	fact.Namespace = basetypes.LexicalNamespaceType
	b.add(fact)
}

// using defers namespace contributions until all exact source declarations have been recorded.
func (b *builder) using(node *tsitter.Node, scope int) {
	if node.NamedChildCount() == 0 {
		b.uncertain(node, scope)
		return
	}
	path := strings.TrimSpace(b.text(node.NamedChild(0)))
	b.imports = append(b.imports, usingInput{node: node, scope: scope, path: path, directive: strings.HasPrefix(strings.TrimSpace(b.text(node)), "using namespace ")})
}

// completeImports shares namespace reopenings before projecting scoped using declarations and directives.
func (b *builder) completeImports() {
	original := append([]basetypes.LexicalBindingFact(nil), b.Snapshot.Bindings...)
	paths := make([]string, 0, len(b.namespaces))
	for path := range b.namespaces {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		scopes := b.namespaces[path]
		for _, scope := range scopes {
			b.namespaceMembers(path, scope, original)
		}
	}
	for _, input := range b.imports {
		b.importNames(input, original)
	}
}

// namespaceMembers copies only declarations visible during this reopening's source interval.
func (b *builder) namespaceMembers(path string, scope int, original []basetypes.LexicalBindingFact) {
	for _, fact := range original {
		if fact.ScopeID == scope || b.paths[fact.ScopeID] != path {
			continue
		}
		bounds := b.Snapshot.Scopes[scope-1]
		if !shared.Before(fact.VisibleFrom, bounds.End) {
			continue
		}
		fact.ScopeID = scope
		if shared.Before(fact.VisibleFrom, bounds.Start) {
			fact.VisibleFrom = bounds.Start
		}
		b.add(fact)
	}
}

// importNames keeps uncertain namespace directives from proving bare global or builtin targets.
func (b *builder) importNames(input usingInput, original []basetypes.LexicalBindingFact) {
	path := input.path
	if selected := b.lookup(path, basetypes.LexicalNamespaceType, input.node); selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalImport {
		path = selected.Binding.TypeName
	}
	found := false
	for _, fact := range original {
		if fact.ScopeID != 1 || (!input.directive && !shared.Before(fact.VisibleFrom, endPosition(input.node))) {
			continue
		}
		if !shared.Before(fact.VisibleFrom, b.Snapshot.Scopes[input.scope-1].End) {
			continue
		}
		name := fact.Name
		if input.directive {
			prefix := path + "::"
			if !strings.HasPrefix(name, prefix) || strings.Contains(strings.TrimPrefix(name, prefix), "::") {
				continue
			}
			name = strings.TrimPrefix(name, prefix)
		} else if name != path {
			continue
		}
		fact.Name = name
		fact.ScopeID = input.scope
		if shared.Before(fact.VisibleFrom, endPosition(input.node)) {
			fact.VisibleFrom = endPosition(input.node)
		}
		if !input.directive {
			parts := strings.Split(name, "::")
			fact.Name = parts[len(parts)-1]
		}
		b.add(fact)
		found = true
	}
	if found {
		return
	}
	if input.directive {
		b.Snapshot.Scopes[input.scope-1].Dynamic = true
		return
	}
	name := input.node.NamedChild(0).ChildByFieldName("name")
	if name == nil {
		b.Snapshot.Scopes[input.scope-1].Dynamic = true
		return
	}
	fact := b.fact(declarationInput{owner: input.node, declarator: input.node, name: name, scope: input.scope, kind: basetypes.LexicalImport})
	fact.TypeName = path
	at := fact.VisibleFrom
	fact.InitializedAt = &at
	b.add(fact)
}

// class records ordinary hiding independently from elaborated and type-only lookup.
func (b *builder) class(node *tsitter.Node, parent int) {
	name := node.ChildByFieldName("name")
	if name != nil && node.ChildByFieldName("body") == nil {
		standalone := node.Parent() != nil && node.Parent().Type() == "declaration" && node.Parent().NamedChildCount() == 1
		if !standalone && b.lookup(b.text(name), basetypes.LexicalNamespaceTag, name).State == basetypes.LexicalBound {
			return
		}
	}
	if name != nil {
		b.typeDeclaration(node, name, parent)
	}
	body := node.ChildByFieldName("body")
	if body == nil {
		return
	}
	own := b.scope(node, parent, basetypes.LexicalClass)
	b.classes[own] = true
	if name != nil {
		b.paths[own] = b.qualified(parent, b.text(name))
	}
	if node.ChildByFieldName("bases") != nil || hasChild(node, "base_class_clause") {
		b.Snapshot.Scopes[own-1].Dynamic = true
	}
	b.children(body, own)
}

// typeDeclaration mirrors one exact source type into explicit type-only and elaborated namespaces.
func (b *builder) typeDeclaration(owner, name *tsitter.Node, scope int) {
	fact := b.fact(declarationInput{owner: owner, declarator: name, name: name, scope: scope, kind: basetypes.LexicalType})
	fact.TypeName = b.qualified(scope, b.text(name))
	at := fact.VisibleFrom
	fact.InitializedAt = &at
	for _, namespace := range []string{"", basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceTag} {
		fact.Namespace = namespace
		b.add(fact)
		b.addQualified(fact, scope)
	}
}

// alias retains the selected type spelling without making a separate value-name selector.
func (b *builder) alias(node *tsitter.Node, scope int) {
	name := node.ChildByFieldName("name")
	if name == nil {
		name = DeclaratorIdentifier(node.ChildByFieldName("declarator"))
	}
	if name == nil {
		b.uncertain(node, scope)
		return
	}
	fact := b.fact(declarationInput{owner: node, declarator: node, name: name, scope: scope, kind: basetypes.LexicalType})
	fact.TypeName = b.typeName(node)
	at := fact.VisibleFrom
	fact.InitializedAt = &at
	b.add(fact)
	b.addQualified(fact, scope)
	fact.Namespace = basetypes.LexicalNamespaceType
	b.add(fact)
	b.addQualified(fact, scope)
}

// completeClasses projects class-complete visibility only into method/default-initializer environments.
func (b *builder) completeClasses() {
	original := append([]basetypes.LexicalBindingFact(nil), b.Snapshot.Bindings...)
	classes := make([]int, 0, len(b.completions))
	for class := range b.completions {
		classes = append(classes, class)
	}
	sort.Ints(classes)
	for _, class := range classes {
		scopes := b.completions[class]
		for _, scope := range scopes {
			b.completeClassScope(original, class, scope)
		}
	}
}

// completeClassScope installs only declarations owned by the enclosing class.
func (b *builder) completeClassScope(original []basetypes.LexicalBindingFact, class, scope int) {
	for _, fact := range original {
		if fact.ScopeID != class {
			continue
		}
		fact.ScopeID = scope
		fact.VisibleFrom = b.Snapshot.Scopes[scope-1].Start
		if fact.InitializedAt != nil {
			at := fact.VisibleFrom
			fact.InitializedAt = &at
		}
		b.add(fact)
	}
}

// hasChild checks a grammar boundary without interpreting source substrings.
func hasChild(node *tsitter.Node, kind string) bool {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if node.NamedChild(i).Type() == kind {
			return true
		}
	}
	return false
}
