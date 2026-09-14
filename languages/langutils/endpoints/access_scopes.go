package endpoints

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callable"
)

// MaterializeDeclarationScope derives parser-owned declaration facts from language visibility metadata.
func MaterializeDeclarationScope(node *basetypes.Node) {
	if node == nil {
		return
	}
	if boundary, ok := declarationScope(node); ok {
		callable.AppendAccessScope(node, boundary)
	}
}

func declarationScope(node *basetypes.Node) (basetypes.AccessScopeFact, bool) {
	visibility, _ := node.Meta[basetypes.MetaVisibility].(string)
	if (node.Language == basetypes.LanguageJavaScript || node.Language == basetypes.LanguageTypeScript) && !declarationHasOwner(node) {
		if exported, known := node.Meta[basetypes.MetaIsExported].(bool); known && !exported {
			return declarationScopeFact(basetypes.AccessScopeModule, ""), true
		}
	}
	scope, root := declarationScopeForVisibility(node, visibility)
	return declarationScopeFact(scope, root), scope != ""
}

func declarationScopeForVisibility(node *basetypes.Node, visibility string) (basetypes.AccessScopeKind, string) {
	switch visibility {
	case basetypes.VisibilityPackage:
		return basetypes.AccessScopePackage, ""
	case basetypes.VisibilityInternal:
		switch node.Language {
		case basetypes.LanguageJava, basetypes.LanguageGo:
			return basetypes.AccessScopePackage, ""
		case basetypes.LanguageKotlin:
			return basetypes.AccessScopeCompilationModule, ""
		case basetypes.LanguageCSharp:
			return basetypes.AccessScopeAssembly, ""
		case basetypes.LanguageRust:
			return basetypes.AccessScopeCrate, ""
		}
	case basetypes.VisibilityPrivateProtected:
		return basetypes.AccessScopeAssembly, ""
	case basetypes.VisibilityPrivate:
		if node.Language == basetypes.LanguageGo {
			return basetypes.AccessScopePackage, ""
		}
		if declarationHasOwner(node) {
			return "", ""
		}
		switch node.Language {
		case basetypes.LanguageC, basetypes.LanguageCpp, basetypes.LanguageKotlin:
			return basetypes.AccessScopeFile, ""
		case basetypes.LanguageRust:
			return basetypes.AccessScopeDirectorySubtree, basetypes.AccessRootCurrentModule
		}
	}
	return "", ""
}

func declarationScopeFact(scope basetypes.AccessScopeKind, root string) basetypes.AccessScopeFact {
	return basetypes.AccessScopeFact{Scope: scope, Root: root, Origin: basetypes.AccessScopeOriginDeclaration}
}

func declarationHasOwner(node *basetypes.Node) bool {
	if node.Kind == basetypes.KindMethod || node.TypeName != "" {
		return true
	}
	receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
	return strings.TrimSpace(receiver) != ""
}
