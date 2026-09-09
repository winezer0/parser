package callable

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
