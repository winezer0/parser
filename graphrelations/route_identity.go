package graphrelations

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

const routeIdentitySeparator = "\x00"

// RouteIdentityKey includes the HTTP method in the registration identity.
func RouteIdentityKey(node *basetypes.Node) string {
	return RouteSiteKey(node) + routeIdentitySeparator + RouteMethod(node)
}

// RouteSiteKey identifies a route registration without combining distinct scopes or source lines.
// Unlocated facts retain their own identity rather than being guessed to share a registration.
func RouteSiteKey(node *basetypes.Node) string {
	if node == nil {
		return ""
	}
	if node.FilePath == "" || node.StartLine == 0 {
		return node.ID
	}
	registration := ""
	if routeIdentityText(node, basetypes.MetaFrameworkBindingStatus) == string(basetypes.FrameworkBindingAuthoritative) {
		registration = routeIdentityText(node, basetypes.MetaFrameworkRegistrationID)
	}
	if registration == "" {
		if node.StartCol <= 0 {
			return node.ID
		}
		registration = strconv.Itoa(node.StartCol)
	}
	return strings.Join([]string{node.ScopeID, node.ProjectID, strings.ToLower(node.Language), filepath.ToSlash(node.FilePath), strconv.Itoa(node.StartLine), registration, RoutePath(node)}, routeIdentitySeparator)
}

// RouteMethod returns the explicit HTTP method, falling back to the HTTP contract identity.
func RouteMethod(node *basetypes.Node) string {
	method := routeIdentityText(node, basetypes.MetaHTTPMethod)
	if method == "" {
		parts := strings.SplitN(routeIdentityText(node, basetypes.MetaContractID), "::", 3)
		if len(parts) == 3 && strings.EqualFold(parts[0], basetypes.ContractHTTP) {
			method = parts[1]
		}
	}
	return strings.ToUpper(strings.TrimSpace(method))
}

// RoutePath normalizes the declared path without modifying the source node.
func RoutePath(node *basetypes.Node) string {
	if node == nil {
		return ""
	}
	path := routeIdentityText(node, basetypes.MetaPath)
	if path == "" {
		parts := strings.SplitN(routeIdentityText(node, basetypes.MetaContractID), "::", 3)
		if len(parts) == 3 && strings.EqualFold(parts[0], basetypes.ContractHTTP) {
			path = parts[2]
		}
	}
	if path == "" {
		path = node.Name
		parts := strings.SplitN(path, "::", 3)
		if len(parts) == 3 && strings.EqualFold(parts[0], basetypes.ContractHTTP) {
			path = parts[2]
		}
	}
	path, _ = NormalizeRoutePath(path)
	return path
}

// routeIdentityText reads route metadata from either an event or its contract projection.
func routeIdentityText(node *basetypes.Node, key string) string {
	if node == nil {
		return ""
	}
	if text, ok := node.Meta[key].(string); ok && text != "" {
		return text
	}
	if nested, ok := node.Meta[basetypes.MetaContractMeta].(map[string]any); ok {
		text, _ := nested[key].(string)
		return text
	}
	return ""
}
