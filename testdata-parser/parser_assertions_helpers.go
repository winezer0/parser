package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== Helper functions =====================

// findNode searches for a node by Kind and Name.
func findNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, n := range result.Nodes {
		if n.Kind == kind && n.Name == name {
			return n
		}
	}
	return nil
}

// findNodeKind finds all nodes of a given Kind.
func findNodeKind(result *basetypes.ExtractionResult, kind basetypes.NodeKind) []*basetypes.Node {
	var nodes []*basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == kind {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// findEdge finds all edges of a specific Kind.
func findEdge(result *basetypes.ExtractionResult, kind basetypes.EdgeKind) []*basetypes.Edge {
	var edges []*basetypes.Edge
	for _, e := range result.Edges {
		if e.Kind == kind {
			edges = append(edges, e)
		}
	}
	return edges
}

// findEdgeFrom finds edges originating from a specific node.
func findEdgeFrom(result *basetypes.ExtractionResult, kind basetypes.EdgeKind, fromID string) []*basetypes.Edge {
	var edges []*basetypes.Edge
	for _, e := range result.Edges {
		if e.Kind == kind && e.From == fromID {
			edges = append(edges, e)
		}
	}
	return edges
}

// mustGetMeta retrieves a metadata field from a node; calls t.Error on failure.
func mustGetMeta(t *testing.T, n *basetypes.Node, key string) any {
	t.Helper()
	if n.Meta == nil {
		t.Errorf("node %s(%s) has no meta", n.Kind, n.Name)
		return nil
	}
	v, ok := n.Meta[key]
	if !ok {
		t.Errorf("node %s(%s) missing meta key %q", n.Kind, n.Name, key)
	}
	return v
}

// metaStr retrieves a string value from a node's metadata.
func metaStr(t *testing.T, n *basetypes.Node, key string) string {
	t.Helper()
	if n.Meta == nil {
		return ""
	}
	v, ok := n.Meta[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

// hasFileNode checks whether a file node exists for the given file path.
func hasFileNode(result *basetypes.ExtractionResult, filePath string) bool {
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFile && strings.HasSuffix(n.Name, filePath) {
			return true
		}
	}
	return false
}
