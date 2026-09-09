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

// MarkParsedAccessBoundaries marks parser output before index identities are available.
func MarkParsedAccessBoundaries(node *Node) {
	if node == nil {
		return
	}
	if node.AccessBoundaryState == "" || node.AccessBoundaryState == AccessBoundaryStateUnknown {
		node.AccessBoundaryState = AccessBoundaryStateParsed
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

func cloneAccessBoundaries(boundaries []AccessBoundaryFact) []AccessBoundaryFact {
	result := make([]AccessBoundaryFact, len(boundaries))
	copy(result, boundaries)
	for index := range result {
		result[index].Grants = append([]AccessGrant(nil), result[index].Grants...)
	}
	return result
}
