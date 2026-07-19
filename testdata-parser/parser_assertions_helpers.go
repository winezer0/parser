package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== 辅助函数 =====================

// findNode 按 Kind 和 Name 查找节点
func findNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, n := range result.Nodes {
		if n.Kind == kind && n.Name == name {
			return n
		}
	}
	return nil
}

// findNodeKind 按 Kind 查找所有节点
func findNodeKind(result *basetypes.ExtractionResult, kind basetypes.NodeKind) []*basetypes.Node {
	var nodes []*basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == kind {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// findEdge 查找特定类型的边
func findEdge(result *basetypes.ExtractionResult, kind basetypes.EdgeKind) []*basetypes.Edge {
	var edges []*basetypes.Edge
	for _, e := range result.Edges {
		if e.Kind == kind {
			edges = append(edges, e)
		}
	}
	return edges
}

// findEdgeFrom 查找从特定节点出发的边
func findEdgeFrom(result *basetypes.ExtractionResult, kind basetypes.EdgeKind, fromID string) []*basetypes.Edge {
	var edges []*basetypes.Edge
	for _, e := range result.Edges {
		if e.Kind == kind && e.From == fromID {
			edges = append(edges, e)
		}
	}
	return edges
}

// mustGetMeta 获取节点元数据字段，失败则 t.Error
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

// metaStr 获取元数据字符串值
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

// hasNodeWithFile 检查是否存在特定文件路径的 file 节点
func hasFileNode(result *basetypes.ExtractionResult, filePath string) bool {
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFile && strings.HasSuffix(n.Name, filePath) {
			return true
		}
	}
	return false
}
