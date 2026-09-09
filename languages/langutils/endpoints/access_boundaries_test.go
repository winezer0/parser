package endpoints

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/callable"
)

// TestMaterializeDeclarationBoundary verifies every language-owned declaration mapping.
func TestMaterializeDeclarationBoundary(t *testing.T) {
	tests := []struct {
		name       string
		language   string
		visibility string
		exported   any
		typeName   string
		wantScope  basetypes.AccessBoundaryScope
		wantRoot   string
	}{
		{name: "package visibility", language: basetypes.LanguageJava, visibility: basetypes.VisibilityPackage, wantScope: basetypes.AccessScopePackage},
		{name: "go internal", language: basetypes.LanguageGo, visibility: basetypes.VisibilityInternal, wantScope: basetypes.AccessScopePackage},
		{name: "java internal", language: basetypes.LanguageJava, visibility: basetypes.VisibilityInternal, wantScope: basetypes.AccessScopePackage},
		{name: "kotlin internal", language: basetypes.LanguageKotlin, visibility: basetypes.VisibilityInternal, wantScope: basetypes.AccessScopeCompilationModule},
		{name: "csharp internal", language: basetypes.LanguageCSharp, visibility: basetypes.VisibilityInternal, wantScope: basetypes.AccessScopeAssembly},
		{name: "rust internal", language: basetypes.LanguageRust, visibility: basetypes.VisibilityInternal, wantScope: basetypes.AccessScopeCrate},
		{name: "private protected", language: basetypes.LanguageCSharp, visibility: basetypes.VisibilityPrivateProtected, wantScope: basetypes.AccessScopeAssembly},
		{name: "go private", language: basetypes.LanguageGo, visibility: basetypes.VisibilityPrivate, wantScope: basetypes.AccessScopePackage},
		{name: "c private", language: basetypes.LanguageC, visibility: basetypes.VisibilityPrivate, wantScope: basetypes.AccessScopeFile},
		{name: "cpp private", language: basetypes.LanguageCpp, visibility: basetypes.VisibilityPrivate, wantScope: basetypes.AccessScopeFile},
		{name: "kotlin private", language: basetypes.LanguageKotlin, visibility: basetypes.VisibilityPrivate, wantScope: basetypes.AccessScopeFile},
		{name: "rust private", language: basetypes.LanguageRust, visibility: basetypes.VisibilityPrivate, wantScope: basetypes.AccessScopeDirectorySubtree, wantRoot: basetypes.AccessRootCurrentModule},
		{name: "typescript unexported", language: basetypes.LanguageTypeScript, exported: false, wantScope: basetypes.AccessScopeModule},
		{name: "javascript exported", language: basetypes.LanguageJavaScript, exported: true},
		{name: "owned private", language: basetypes.LanguageCSharp, visibility: basetypes.VisibilityPrivate, typeName: "Service"},
		{name: "public", language: basetypes.LanguageJava, visibility: basetypes.VisibilityPublic},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node := &basetypes.Node{Language: test.language, TypeName: test.typeName, Meta: map[string]any{basetypes.MetaVisibility: test.visibility}}
			if test.exported != nil {
				node.Meta[basetypes.MetaIsExported] = test.exported
			}
			MaterializeDeclarationBoundary(node)
			boundaries := callable.AccessBoundaries(node)
			if test.wantScope == "" {
				if len(boundaries) != 0 {
					t.Fatalf("boundaries = %#v, want none", boundaries)
				}
				return
			}
			want := []basetypes.AccessBoundaryFact{{Scope: test.wantScope, Root: test.wantRoot, Origin: basetypes.AccessBoundaryOriginDeclaration}}
			if !reflect.DeepEqual(boundaries, want) {
				t.Fatalf("boundaries = %#v, want %#v", boundaries, want)
			}
		})
	}
	MaterializeDeclarationBoundary(nil)
}

// TestDeclarationHasOwnerSupportsReceiverMetadata verifies receiver-owned declarations are not file scoped.
func TestDeclarationHasOwnerSupportsReceiverMetadata(t *testing.T) {
	node := &basetypes.Node{Language: basetypes.LanguageCSharp, Meta: map[string]any{
		basetypes.MetaVisibility: basetypes.VisibilityPrivate,
		basetypes.MetaReceiver:   "Service",
	}}
	MaterializeDeclarationBoundary(node)
	if boundaries := callable.AccessBoundaries(node); len(boundaries) != 0 {
		t.Fatalf("boundaries = %#v, want none", boundaries)
	}
}
