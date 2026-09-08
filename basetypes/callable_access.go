package basetypes

import "strings"

// AccessBoundaryFact describes one independently required declaration or container boundary.
type AccessBoundaryFact struct {
	Scope            string   `json:"scope"`
	Root             string   `json:"root,omitempty"`
	Identity         string   `json:"identity,omitempty"`
	FriendIdentities []string `json:"friend_identities,omitempty"`
	Origin           string   `json:"origin"`
}

// NormalizeDeclarationAccess emits unresolved declaration boundaries from parser facts.
func NormalizeDeclarationAccess(node *Node) {
	if node == nil {
		return
	}
	boundary, ok := declarationAccessBoundary(node)
	if ok {
		AppendAccessBoundary(node, boundary)
	}
}

// AccessBoundaries returns a defensive copy of normalized boundary facts.
func AccessBoundaries(node *Node) []AccessBoundaryFact {
	if node == nil || node.Meta == nil {
		return nil
	}
	switch value := node.Meta[MetaAccessBoundaries].(type) {
	case []AccessBoundaryFact:
		return cloneAccessBoundaries(value)
	case []any:
		boundaries := make([]AccessBoundaryFact, 0, len(value))
		for _, item := range value {
			if boundary, ok := decodeAccessBoundary(item); ok {
				boundaries = append(boundaries, boundary)
			}
		}
		return boundaries
	default:
		return nil
	}
}

// SetAccessBoundaries replaces normalized boundary facts.
func SetAccessBoundaries(node *Node, boundaries []AccessBoundaryFact) {
	if node == nil {
		return
	}
	if node.Meta == nil {
		node.Meta = make(map[string]any)
	}
	if len(boundaries) == 0 {
		delete(node.Meta, MetaAccessBoundaries)
		return
	}
	node.Meta[MetaAccessBoundaries] = cloneAccessBoundaries(boundaries)
}

// AppendAccessBoundary appends a unique normalized boundary fact.
func AppendAccessBoundary(node *Node, boundary AccessBoundaryFact) {
	boundaries := AccessBoundaries(node)
	for index, current := range boundaries {
		if current.Scope == boundary.Scope && current.Root == boundary.Root && current.Identity == boundary.Identity && current.Origin == boundary.Origin {
			boundaries[index].FriendIdentities = mergeBoundaryFriends(current.FriendIdentities, boundary.FriendIdentities)
			SetAccessBoundaries(node, boundaries)
			return
		}
	}
	SetAccessBoundaries(node, append(boundaries, boundary))
}

func mergeBoundaryFriends(current, incoming []string) []string {
	merged := append([]string(nil), current...)
	seen := make(map[string]struct{}, len(merged)+len(incoming))
	for _, friend := range merged {
		seen[friend] = struct{}{}
	}
	for _, friend := range incoming {
		friend = strings.TrimSpace(friend)
		if friend == "" {
			continue
		}
		if _, exists := seen[friend]; exists {
			continue
		}
		seen[friend] = struct{}{}
		merged = append(merged, friend)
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

func declarationAccessScope(node *Node, visibility string) (string, string) {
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
		result[index].FriendIdentities = append([]string(nil), result[index].FriendIdentities...)
	}
	return result
}

func decodeAccessBoundary(value any) (AccessBoundaryFact, bool) {
	boundary, ok := value.(map[string]any)
	if !ok {
		return AccessBoundaryFact{Scope: AccessScopeInvalid}, true
	}
	fact := AccessBoundaryFact{Scope: stringValue(boundary["scope"]), Root: stringValue(boundary["root"]),
		Identity: stringValue(boundary["identity"]), Origin: stringValue(boundary["origin"])}
	if friends, ok := boundary["friend_identities"].([]any); ok {
		for _, friend := range friends {
			if value := stringValue(friend); value != "" {
				fact.FriendIdentities = append(fact.FriendIdentities, value)
			}
		}
	}
	if fact.Scope == "" || fact.Origin == "" {
		fact.Scope = AccessScopeInvalid
	}
	return fact, true
}

func stringValue(value any) string {
	result, _ := value.(string)
	return result
}
