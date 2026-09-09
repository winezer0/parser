package basetypes

import "strings"

// AccessGrant describes an identity authorized by a boundary.
type AccessGrant struct {
	Identity string            `json:"identity"`
	Origin   AccessGrantOrigin `json:"origin"`
}

// AccessBoundaryFact describes one independently required declaration or container boundary.
type AccessBoundaryFact struct {
	Scope    AccessBoundaryScope  `json:"scope"`
	Root     string               `json:"root,omitempty"`
	Identity string               `json:"identity,omitempty"`
	Grants   []AccessGrant        `json:"grants,omitempty"`
	Origin   AccessBoundaryOrigin `json:"origin"`
}

// NormalizeDeclarationAccess emits unresolved declaration boundaries from parser facts.
func NormalizeDeclarationAccess(node *Node) {
	if node == nil {
		return
	}
	if node.AccessBoundaryState == "" || node.AccessBoundaryState == AccessBoundaryStateUnknown {
		node.AccessBoundaryState = AccessBoundaryStateParsed
	}
	boundary, ok := declarationAccessBoundary(node)
	if ok {
		AppendAccessBoundary(node, boundary)
	}
}

// AccessBoundaries returns a defensive copy of normalized boundary facts.
func AccessBoundaries(node *Node) []AccessBoundaryFact {
	if node == nil {
		return nil
	}
	return cloneAccessBoundaries(node.AccessBoundaries)
}

// SetAccessBoundaries replaces normalized boundary facts.
func SetAccessBoundaries(node *Node, boundaries []AccessBoundaryFact) {
	if node == nil {
		return
	}
	node.AccessBoundaries = cloneAccessBoundaries(boundaries)
}

// AppendAccessBoundary appends a unique normalized boundary fact.
func AppendAccessBoundary(node *Node, boundary AccessBoundaryFact) {
	boundaries := AccessBoundaries(node)
	for index, current := range boundaries {
		if current.Scope == boundary.Scope && current.Root == boundary.Root && current.Identity == boundary.Identity && current.Origin == boundary.Origin {
			boundaries[index].Grants = mergeBoundaryGrants(current.Grants, boundary.Grants)
			SetAccessBoundaries(node, boundaries)
			return
		}
	}
	SetAccessBoundaries(node, append(boundaries, boundary))
}

func mergeBoundaryGrants(current, incoming []AccessGrant) []AccessGrant {
	merged := append([]AccessGrant(nil), current...)
	seen := make(map[string]struct{}, len(merged)+len(incoming))
	for _, grant := range merged {
		seen[string(grant.Origin)+"\x00"+grant.Identity] = struct{}{}
	}
	for _, grant := range incoming {
		grant.Identity = strings.TrimSpace(grant.Identity)
		if grant.Identity == "" {
			continue
		}
		key := string(grant.Origin) + "\x00" + grant.Identity
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		merged = append(merged, grant)
	}
	return merged
}

func declarationAccessBoundary(node *Node) (AccessBoundaryFact, bool) {
	visibility, _ := node.Meta[MetaVisibility].(string)
	if (node.Language == LanguageJavaScript || node.Language == LanguageTypeScript) && !declarationHasOwner(node) {
		if exported, known := node.Meta[MetaIsExported].(bool); known && !exported {
			return AccessBoundaryFact{Scope: AccessScopeModule, Origin: AccessBoundaryOriginDeclaration}, true
		}
	}
	scope, root := declarationAccessScope(node, visibility)
	return AccessBoundaryFact{Scope: scope, Root: root, Origin: AccessBoundaryOriginDeclaration}, scope != ""
}

func declarationAccessScope(node *Node, visibility string) (AccessBoundaryScope, string) {
	switch visibility {
	case VisibilityPackage:
		return AccessScopePackage, ""
	case VisibilityInternal:
		switch node.Language {
		case LanguageJava, LanguageGo:
			return AccessScopePackage, ""
		case LanguageKotlin:
			return AccessScopeCompilationModule, ""
		case LanguageCSharp:
			return AccessScopeAssembly, ""
		case LanguageRust:
			return AccessScopeCrate, ""
		}
	case VisibilityPrivateProtected:
		return AccessScopeAssembly, ""
	case VisibilityPrivate:
		if node.Language == LanguageGo {
			return AccessScopePackage, ""
		}
		if declarationHasOwner(node) {
			return "", ""
		}
		switch node.Language {
		case LanguageC, LanguageCpp, LanguageKotlin:
			return AccessScopeFile, ""
		case LanguageRust:
			return AccessScopeDirectorySubtree, AccessRootCurrentModule
		}
	}
	return "", ""
}

func declarationHasOwner(node *Node) bool {
	if node.Kind == KindMethod || node.TypeName != "" {
		return true
	}
	receiver, _ := node.Meta[MetaReceiver].(string)
	return strings.TrimSpace(receiver) != ""
}

func cloneAccessBoundaries(boundaries []AccessBoundaryFact) []AccessBoundaryFact {
	result := make([]AccessBoundaryFact, len(boundaries))
	copy(result, boundaries)
	for index := range result {
		result[index].Grants = append([]AccessGrant(nil), result[index].Grants...)
	}
	return result
}
