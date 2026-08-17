package memstore

import (
	"iter"

	"github.com/winezer0/parser/basetypes"
)

// These aliases keep the memory-store unit tests focused on backend behavior.
// They are test-only and are not part of the production API.
func (m *MemoryStore) GetNode(id string) *basetypes.Node             { return m.getNode(id) }
func (m *MemoryStore) GetOutEdges(id string) []*basetypes.Edge       { return m.getOutEdges(id) }
func (m *MemoryStore) GetInEdges(id string) []*basetypes.Edge        { return m.getInEdges(id) }
func (m *MemoryStore) AllNodes() []*basetypes.Node                   { return m.allNodes() }
func (m *MemoryStore) AllEdges() []*basetypes.Edge                   { return m.allEdges() }
func (m *MemoryStore) GetFileNodes(path string) []*basetypes.Node    { return m.getFileNodes(path) }
func (m *MemoryStore) GetRepoNodes(repo string) []*basetypes.Node    { return m.getRepoNodes(repo) }
func (m *MemoryStore) FindNodesByName(name string) []*basetypes.Node { return m.findNodesByName(name) }
func (m *MemoryStore) FindNodesByNameInRepo(name, repo string) []*basetypes.Node {
	return m.findNodesByNameInRepo(name, repo)
}
func (m *MemoryStore) GetNodeByQualName(name string) *basetypes.Node {
	return m.getNodeByQualName(name)
}
func (m *MemoryStore) GetNodesByIDs(ids []string) map[string]*basetypes.Node {
	return m.getNodesByIDs(ids)
}
func (m *MemoryStore) NodesByKind(kind basetypes.NodeKind) iter.Seq[*basetypes.Node] {
	return m.nodesByKind(kind)
}
func (m *MemoryStore) EdgesByKind(kind basetypes.EdgeKind) iter.Seq[*basetypes.Edge] {
	return m.edgesByKind(kind)
}
func (m *MemoryStore) NodeCount() int { return m.nodeCount() }
