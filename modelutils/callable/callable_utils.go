package callable

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// MarkParsedAccessScopes marks parser output before index identities are available.
func MarkParsedAccessScopes(node *basetypes.Node) {
	if node == nil {
		return
	}
	if node.AccessScopeState == "" || node.AccessScopeState == basetypes.AccessScopeStateUnknown {
		node.AccessScopeState = basetypes.AccessScopeStateParsed
	}
}

// AccessScopes returns a defensive copy of normalized boundary facts.
func AccessScopes(node *basetypes.Node) []basetypes.AccessScopeFact {
	if node == nil {
		return nil
	}
	return cloneAccessScopes(node.AccessScopes)
}

// SetAccessScopes replaces normalized boundary facts.
func SetAccessScopes(node *basetypes.Node, boundaries []basetypes.AccessScopeFact) {
	if node == nil {
		return
	}
	node.AccessScopes = cloneAccessScopes(boundaries)
}

// AppendAccessScope appends a unique normalized boundary fact.
func AppendAccessScope(node *basetypes.Node, boundary basetypes.AccessScopeFact) {
	boundaries := AccessScopes(node)
	for index, current := range boundaries {
		if current.Scope == boundary.Scope && current.Root == boundary.Root && current.Identity == boundary.Identity && current.Origin == boundary.Origin {
			boundaries[index].Grants = mergeScopeGrants(current.Grants, boundary.Grants)
			SetAccessScopes(node, boundaries)
			return
		}
	}
	SetAccessScopes(node, append(boundaries, boundary))
}

func mergeScopeGrants(current, incoming []basetypes.AccessGrant) []basetypes.AccessGrant {
	merged := append([]basetypes.AccessGrant(nil), current...)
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

func cloneAccessScopes(boundaries []basetypes.AccessScopeFact) []basetypes.AccessScopeFact {
	result := make([]basetypes.AccessScopeFact, len(boundaries))
	copy(result, boundaries)
	for index := range result {
		result[index].Grants = append([]basetypes.AccessGrant(nil), result[index].Grants...)
	}
	return result
}
