package graphrelations

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestRouteIdentityKeepsDistinctRegistrations protects scope, line and method separation.
func TestRouteIdentityKeepsDistinctRegistrations(t *testing.T) {
	n := &basetypes.Node{ID: "route", ScopeID: "scope", ProjectID: "project", Language: basetypes.LanguageGo, FilePath: "routes.go", StartLine: 8, StartCol: 1, Name: "/items/:id", Meta: map[string]any{basetypes.MetaHTTPMethod: "get"}}
	key := RouteSiteKey(n)
	require.NotEmpty(t, RouteIdentityKey(n))
	require.Equal(t, "GET", RouteMethod(n))
	require.Equal(t, "/items/{p1}", RoutePath(n))
	other := *n
	other.StartLine++
	require.NotEqual(t, key, RouteSiteKey(&other))
	other = *n
	other.ScopeID = "other"
	require.NotEqual(t, key, RouteSiteKey(&other))
	other = *n
	other.StartLine = 0
	require.Equal(t, other.ID, RouteSiteKey(&other))
	require.Empty(t, RouteSiteKey(nil))
	require.Empty(t, RouteMethod(nil))
	require.Empty(t, RoutePath(nil))
	contract := &basetypes.Node{Meta: map[string]any{basetypes.MetaContractID: "http::POST::/items"}}
	require.Equal(t, "POST", RouteMethod(contract))
	require.Equal(t, "/items", RoutePath(contract))
	nested := &basetypes.Node{Meta: map[string]any{basetypes.MetaContractMeta: map[string]any{basetypes.MetaHTTPMethod: "get", basetypes.MetaPath: "/nested"}}}
	require.Equal(t, "GET", RouteMethod(nested))
	require.Equal(t, "/nested", RoutePath(nested))
}

// TestRouteIdentityRequiresRegistrationEvidence protects same-line registrations and uncertain methods.
func TestRouteIdentityRequiresRegistrationEvidence(t *testing.T) {
	a := &basetypes.Node{ID: "a", FilePath: "routes.go", StartLine: 1, StartCol: 2, Name: "/items", Meta: map[string]any{basetypes.MetaHTTPMethod: "GET"}}
	b := *a
	b.ID = "b"
	b.StartCol = 20
	require.NotEqual(t, RouteIdentityKey(a), RouteIdentityKey(&b))
	b.StartCol = 0
	a.StartCol = 0
	require.NotEqual(t, RouteSiteKey(a), RouteSiteKey(&b))
	a.Meta = map[string]any{basetypes.MetaFrameworkRegistrationID: "registration", basetypes.MetaFrameworkBindingStatus: string(basetypes.FrameworkBindingAuthoritative)}
	b.Meta = graphIdentityMetaCopy(a.Meta)
	require.Equal(t, RouteSiteKey(a), RouteSiteKey(&b))
	b.Meta[basetypes.MetaFrameworkBindingStatus] = string(basetypes.FrameworkBindingCandidate)
	require.NotEqual(t, RouteSiteKey(a), RouteSiteKey(&b))
	require.Equal(t, "/items", RoutePath(&basetypes.Node{Name: "http::GET::/items"}))
}

// graphIdentityMetaCopy isolates the metadata under test.
func graphIdentityMetaCopy(source map[string]any) map[string]any {
	copy := make(map[string]any, len(source))
	for key, value := range source {
		copy[key] = value
	}
	return copy
}
