package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// namespacePath retrieves semantic namespace identity independently of import bodies.
func (b *builder) namespacePath(scope int) string {
	for scope != 0 {
		if path, exists := b.namespacePaths[scope]; exists {
			return path
		}
		scope = b.Snapshot.Scopes[scope-1].ParentID
	}
	return ""
}

// qualifiedNamespace combines nested namespace declarations without merging aliases.
func (b *builder) qualifiedNamespace(parent int, node *tsitter.Node) string {
	name := b.text(node.ChildByFieldName("name"))
	if outer := b.namespacePath(parent); outer != "" {
		return outer + "." + name
	}
	return name
}

// shareNamespaceTypes shares source members across bodies of the same namespace only.
func (b *builder) shareNamespaceTypes() {
	members := make(map[string][]basetypes.LexicalBindingFact)
	for _, fact := range b.Snapshot.Bindings {
		if path, exists := b.declarationSpaces[fact.ScopeID]; exists && fact.Kind == basetypes.LexicalType {
			members[path] = append(members[path], fact)
		}
	}
	for _, scope := range b.Snapshot.Scopes {
		path, exists := b.declarationSpaces[scope.ID]
		if !exists {
			continue
		}
		for _, fact := range members[path] {
			b.shareNamespaceType(scope.ID, fact)
		}
	}
}

// shareNamespaceType preserves source identity and rejects ambiguous duplicate types.
func (b *builder) shareNamespaceType(scope int, fact basetypes.LexicalBindingFact) {
	if fact.ScopeID == scope {
		return
	}
	if index, exists := b.BindingNamespace(scope, fact.Name, fact.Namespace); exists {
		previous := &b.Snapshot.Bindings[index]
		if previous.Declaration != fact.Declaration {
			previous.InitializedAt = nil
		}
		return
	}
	fact.ScopeID = scope
	fact.VisibleFrom = b.Snapshot.Scopes[scope-1].Start
	if fact.InitializedAt != nil {
		at := fact.VisibleFrom
		fact.InitializedAt = &at
	}
	b.AddBinding(fact)
}
