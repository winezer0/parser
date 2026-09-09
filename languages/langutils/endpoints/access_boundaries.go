package endpoints

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/callable"
)

// MaterializeDeclarationBoundary derives parser-owned declaration facts from language visibility metadata.
func MaterializeDeclarationBoundary(node *basetypes.Node) {
	if node == nil {
		return
	}
	if boundary, ok := declarationBoundary(node); ok {
		callable.AppendAccessBoundary(node, boundary)
	}
}

func declarationBoundary(node *basetypes.Node) (basetypes.AccessBoundaryFact, bool) {
	visibility, _ := node.Meta[basetypes.MetaVisibility].(string)
	if (node.Language == basetypes.LanguageJavaScript || node.Language == basetypes.LanguageTypeScript) && !declarationHasOwner(node) {
		if exported, known := node.Meta[basetypes.MetaIsExported].(bool); known && !exported {
			return declarationBoundaryFact(basetypes.AccessScopeModule, ""), true
		}
	}
	scope, root := declarationScope(node, visibility)
	return declarationBoundaryFact(scope, root), scope != ""
}

func declarationScope(node *basetypes.Node, visibility string) (basetypes.AccessBoundaryScope, string) {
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

func declarationBoundaryFact(scope basetypes.AccessBoundaryScope, root string) basetypes.AccessBoundaryFact {
	return basetypes.AccessBoundaryFact{Scope: scope, Root: root, Origin: basetypes.AccessBoundaryOriginDeclaration}
}

func declarationHasOwner(node *basetypes.Node) bool {
	if node.Kind == basetypes.KindMethod || node.TypeName != "" {
		return true
	}
	receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
	return strings.TrimSpace(receiver) != ""
}
