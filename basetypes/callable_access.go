package basetypes

import "strings"

// NormalizeDeclarationAccess stamps the access-scope protocol implied by source-language declaration facts.
func NormalizeDeclarationAccess(node *Node) {
	if node == nil {
		return
	}
	if node.Meta == nil {
		node.Meta = make(map[string]any)
	}
	if scope, _ := node.Meta[MetaAccessScope].(string); scope == "" {
		if scope = declarationAccessScope(node); scope != "" {
			node.Meta[MetaAccessScope] = scope
		}
	}
	FillDeclarationAccessIdentity(node)
}

// FillDeclarationAccessIdentity completes an access boundary after stable code-unit identities are available.
func FillDeclarationAccessIdentity(node *Node) {
	if node == nil || node.Meta == nil {
		return
	}
	if identity, _ := node.Meta[MetaAccessID].(string); identity != "" {
		return
	}
	scope, _ := node.Meta[MetaAccessScope].(string)
	identity := declarationAccessIdentity(node, scope)
	if identity != "" {
		node.Meta[MetaAccessID] = identity
	}
}

func declarationAccessScope(node *Node) string {
	visibility, _ := node.Meta[MetaVisibility].(string)
	if (node.Language == LanguageJavaScript || node.Language == LanguageTypeScript) && !declarationHasOwner(node) {
		if exported, known := node.Meta[MetaIsExported].(bool); known && !exported {
			return AccessScopeModule
		}
	}
	switch visibility {
	case VisibilityPackage:
		return AccessScopePackage
	case VisibilityInternal:
		return internalAccessScope(node.Language)
	case VisibilityPrivate:
		return privateAccessScope(node)
	case VisibilityPrivateProtected:
		return AccessScopeProject
	default:
		return ""
	}
}

func internalAccessScope(language string) string {
	switch language {
	case LanguageJava, LanguageGo:
		return AccessScopePackage
	case LanguageKotlin, LanguageCSharp, LanguageRust:
		return AccessScopeProject
	default:
		return ""
	}
}

func privateAccessScope(node *Node) string {
	if node.Language == LanguageGo {
		return AccessScopePackage
	}
	if declarationHasOwner(node) {
		return ""
	}
	switch node.Language {
	case LanguageC, LanguageCpp, LanguageKotlin:
		return AccessScopeFile
	case LanguageRust:
		if _, exists := node.Meta[MetaAccessRoot]; !exists {
			node.Meta[MetaAccessRoot] = AccessRootCurrentModule
		}
		return AccessScopeDirectorySubtree
	default:
		return ""
	}
}

func declarationHasOwner(node *Node) bool {
	if node == nil {
		return false
	}
	if node.Kind == KindMethod || node.TypeName != "" {
		return true
	}
	receiver, _ := node.Meta[MetaReceiver].(string)
	return strings.TrimSpace(receiver) != ""
}

func declarationAccessIdentity(node *Node, scope string) string {
	switch scope {
	case AccessScopeFile:
		return NormalizePhysicalPath(node.FilePath)
	case AccessScopePackage, AccessScopeModule:
		return node.UnitID
	case AccessScopeProject, AccessScopeDirectorySubtree:
		if node.ProjectID == "" {
			return ""
		}
		return strings.Join([]string{node.WorkspaceID, node.RepoPrefix, node.ProjectID}, "::")
	default:
		return ""
	}
}
