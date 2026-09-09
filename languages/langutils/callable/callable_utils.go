package callable

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// MarkParsedAccessBoundaries marks parser output before index identities are available.
func MarkParsedAccessBoundaries(node *basetypes.Node) {
	if node == nil {
		return
	}
	if node.AccessBoundaryState == "" || node.AccessBoundaryState == basetypes.AccessBoundaryStateUnknown {
		node.AccessBoundaryState = basetypes.AccessBoundaryStateParsed
	}
}

// AccessBoundaries returns a defensive copy of normalized boundary facts.
func AccessBoundaries(node *basetypes.Node) []basetypes.AccessBoundaryFact {
	if node == nil {
		return nil
	}
	return cloneAccessBoundaries(node.AccessBoundaries)
}

// SetAccessBoundaries replaces normalized boundary facts.
func SetAccessBoundaries(node *basetypes.Node, boundaries []basetypes.AccessBoundaryFact) {
	if node == nil {
		return
	}
	node.AccessBoundaries = cloneAccessBoundaries(boundaries)
}

// AppendAccessBoundary appends a unique normalized boundary fact.
func AppendAccessBoundary(node *basetypes.Node, boundary basetypes.AccessBoundaryFact) {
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

func mergeBoundaryGrants(current, incoming []basetypes.AccessGrant) []basetypes.AccessGrant {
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

func cloneAccessBoundaries(boundaries []basetypes.AccessBoundaryFact) []basetypes.AccessBoundaryFact {
	result := make([]basetypes.AccessBoundaryFact, len(boundaries))
	copy(result, boundaries)
	for index := range result {
		result[index].Grants = append([]basetypes.AccessGrant(nil), result[index].Grants...)
	}
	return result
}
