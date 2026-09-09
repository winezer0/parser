package langutils

import (
	"path"
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// CallableIdentity returns the stable identity used to match a callable across
// parser and indexer stages. Serialized node IDs may legitimately differ in
// fields that are filled at different stages (for example language or arity),
// so candidate selection must not depend on their byte-for-byte equality.
func CallableIdentity(node *basetypes.Node) string {
	if node == nil {
		return ""
	}
	return callableIdentity(
		string(node.Kind), node.Name, node.FilePath, node.StartLine, node.StartCol,
		node.PkgName, node.ScopeID,
	)
}

// CallableIdentityFromID returns the stable callable identity encoded in a
// unified node ID. Invalid IDs return an empty identity.
func CallableIdentityFromID(id string) string {
	if id == "" {
		return ""
	}
	node := basetypes.ToNodeFromID(id)
	if node.NodeKind == "" || node.Name == "" || node.FilePath == "" {
		return ""
	}
	return callableIdentity(
		string(node.NodeKind), node.Name, node.FilePath, node.StartLine, node.StartCol,
		node.PkgName, node.ScopeID,
	)
}

func callableIdentity(kind, name, filePath string, startLine, startCol int, pkgName, scopeID string) string {
	// NUL is not valid in source paths or identifiers and avoids ambiguity when
	// fields are concatenated into a map key.
	return strings.Join([]string{
		kind, name, normalizeCallablePath(filePath),
		strconv.Itoa(startLine), strconv.Itoa(startCol), pkgName, scopeID,
	}, "\x00")
}

func normalizeCallablePath(filePath string) string {
	filePath = strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/")
	if filePath == "" {
		return ""
	}
	return path.Clean(filePath)
}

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
