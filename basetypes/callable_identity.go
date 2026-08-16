package basetypes

import (
	"path"
	"strconv"
	"strings"
)

// CallableIdentity returns the stable identity used to match a callable across
// parser and indexer stages. Serialized node IDs may legitimately differ in
// fields that are filled at different stages (for example language or arity),
// so candidate selection must not depend on their byte-for-byte equality.
func CallableIdentity(node *Node) string {
	if node == nil {
		return ""
	}
	return callableIdentity(
		string(node.Kind), node.Name, node.FilePath, node.StartLine, node.StartCol,
		node.PkgName, node.RepoPrefix, node.WorkspaceID, node.ProjectID,
	)
}

// CallableIdentityFromID returns the stable callable identity encoded in a
// unified node ID. It returns the original value for legacy/non-unified IDs so
// callers retain backward compatibility with older parser integrations.
func CallableIdentityFromID(id string) string {
	if id == "" {
		return ""
	}
	node := ParseUnifiedNodeID(id)
	if node.NodeKind == "" || node.Name == "" || node.FilePath == "" {
		return id
	}
	return callableIdentity(
		string(node.NodeKind), node.Name, node.FilePath, node.StartLine, node.StartCol,
		node.PkgName, node.RepoPrefix, node.WorkspaceID, node.ProjectID,
	)
}

func callableIdentity(kind, name, filePath string, startLine, startCol int, pkgName, repoPrefix, workspaceID, projectID string) string {
	// NUL is not valid in source paths or identifiers and avoids ambiguity when
	// fields are concatenated into a map key.
	return strings.Join([]string{
		kind, name, normalizeCallablePath(filePath),
		strconv.Itoa(startLine), strconv.Itoa(startCol), pkgName, repoPrefix, workspaceID, projectID,
	}, "\x00")
}

func normalizeCallablePath(filePath string) string {
	filePath = strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/")
	if filePath == "" {
		return ""
	}
	return path.Clean(filePath)
}
