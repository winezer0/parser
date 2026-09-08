package basetypes

import "testing"

// TestNormalizeDeclarationAccess verifies language modifiers become explicit access scopes.
func TestNormalizeDeclarationAccess(t *testing.T) {
	tests := []struct {
		name, language, visibility, owner, scope, root string
	}{
		{name: "go private method", language: LanguageGo, visibility: VisibilityPrivate, owner: "Service", scope: AccessScopePackage},
		{name: "java package", language: LanguageJava, visibility: VisibilityPackage, scope: AccessScopePackage},
		{name: "kotlin internal", language: LanguageKotlin, visibility: VisibilityInternal, scope: AccessScopeProject},
		{name: "c file private", language: LanguageC, visibility: VisibilityPrivate, scope: AccessScopeFile},
		{name: "csharp member private", language: LanguageCSharp, visibility: VisibilityPrivate, owner: "Service"},
		{name: "rust private", language: LanguageRust, visibility: VisibilityPrivate, scope: AccessScopeDirectorySubtree, root: AccessRootCurrentModule},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node := &Node{Language: test.language, TypeName: test.owner, FilePath: "src/service.ext", Meta: map[string]any{MetaVisibility: test.visibility}}
			NormalizeDeclarationAccess(node)
			gotScope, _ := node.Meta[MetaAccessScope].(string)
			gotRoot, _ := node.Meta[MetaAccessRoot].(string)
			if gotScope != test.scope || gotRoot != test.root {
				t.Fatalf("access metadata = (%q, %q), want (%q, %q)", gotScope, gotRoot, test.scope, test.root)
			}
		})
	}
}

// TestFillDeclarationAccessIdentity verifies stable scope identities are emitted after indexing context exists.
func TestFillDeclarationAccessIdentity(t *testing.T) {
	tests := []struct{ scope, want string }{
		{scope: AccessScopeFile, want: "src/service.go"},
		{scope: AccessScopePackage, want: "unit"},
		{scope: AccessScopeModule, want: "unit"},
		{scope: AccessScopeProject, want: "workspace::repo::project"},
	}
	for _, test := range tests {
		node := &Node{FilePath: "src/service.go", UnitID: "unit", WorkspaceID: "workspace", RepoPrefix: "repo", ProjectID: "project", Meta: map[string]any{MetaAccessScope: test.scope}}
		FillDeclarationAccessIdentity(node)
		if node.Meta[MetaAccessID] != test.want {
			t.Fatalf("scope %q identity = %v, want %q", test.scope, node.Meta[MetaAccessID], test.want)
		}
	}
}
