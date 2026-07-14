package memstore

import (
	"iter"
	"sync"

	"github.com/winezer0/parser/basetypes"
)

// MemoryStore 是 Store 的内存实现，供外部用户直接传入 nodes/edges 时使用。
// 基于简单 map 索引构建，不依赖 graph_memory 包，避免循环依赖。
type MemoryStore struct {
	nodes       map[string]*basetypes.Node
	nodesByFile map[string][]*basetypes.Node
	nodesByName map[string][]*basetypes.Node
	nodesByRepo map[string][]*basetypes.Node
	nodesByQual map[string]*basetypes.Node
	outEdges    map[string][]*basetypes.Edge
	inEdges     map[string][]*basetypes.Edge
	mu          sync.RWMutex
	resolveMu   sync.Mutex
}

// New 创建一个全新的空内存图谱实例
func New() *MemoryStore {
	m := &MemoryStore{
		nodes:       make(map[string]*basetypes.Node, 0),
		nodesByFile: make(map[string][]*basetypes.Node),
		nodesByName: make(map[string][]*basetypes.Node),
		nodesByRepo: make(map[string][]*basetypes.Node),
		nodesByQual: make(map[string]*basetypes.Node),
		outEdges:    make(map[string][]*basetypes.Edge),
		inEdges:     make(map[string][]*basetypes.Edge),
	}
	return m
}

// NewMemoryStore 从节点与边切片创建内存存储，并建立全部索引。
func NewMemoryStore(nodes []*basetypes.Node, edges []*basetypes.Edge) *MemoryStore {
	m := &MemoryStore{
		nodes:       make(map[string]*basetypes.Node, len(nodes)),
		nodesByFile: make(map[string][]*basetypes.Node),
		nodesByName: make(map[string][]*basetypes.Node),
		nodesByRepo: make(map[string][]*basetypes.Node),
		nodesByQual: make(map[string]*basetypes.Node),
		outEdges:    make(map[string][]*basetypes.Edge),
		inEdges:     make(map[string][]*basetypes.Edge),
	}
	for _, n := range nodes {
		if n != nil {
			m.addNodeLocked(n)
		}
	}
	for _, e := range edges {
		if e != nil {
			m.addEdgeLocked(e)
		}
	}
	return m
}

// GetNode 根据节点 ID 查询单个节点。
func (m *MemoryStore) GetNode(id string) *basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.nodes[id]
}

// AddNode 新增或覆盖单个节点，并维护二级索引。
func (m *MemoryStore) AddNode(n *basetypes.Node) {
	if n == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addNodeLocked(n)
}

// addNodeLocked AddNode 核心实现，调用方必须已持有写锁。
func (m *MemoryStore) addNodeLocked(n *basetypes.Node) {
	if prev, ok := m.nodes[n.ID]; ok && prev != nil {
		m.removeNodeIndexesLocked(prev)
	}
	m.nodes[n.ID] = n
	m.nodesByFile[n.FilePath] = append(m.nodesByFile[n.FilePath], n)
	m.nodesByName[n.Name] = append(m.nodesByName[n.Name], n)
	if n.RepoPrefix != "" {
		m.nodesByRepo[n.RepoPrefix] = append(m.nodesByRepo[n.RepoPrefix], n)
	}
	if n.QualName != "" {
		m.nodesByQual[n.QualName] = n
	}
}

// removeNodeIndexesLocked 从二级索引中移除节点。
func (m *MemoryStore) removeNodeIndexesLocked(n *basetypes.Node) {
	m.nodesByFile[n.FilePath] = removeNodeFromSlice(m.nodesByFile[n.FilePath], n.ID)
	m.nodesByName[n.Name] = removeNodeFromSlice(m.nodesByName[n.Name], n.ID)
	if n.RepoPrefix != "" {
		m.nodesByRepo[n.RepoPrefix] = removeNodeFromSlice(m.nodesByRepo[n.RepoPrefix], n.ID)
	}
	if n.QualName != "" {
		if cur, ok := m.nodesByQual[n.QualName]; ok && cur.ID == n.ID {
			delete(m.nodesByQual, n.QualName)
		}
	}
}

// AddBatch 批量新增节点与边。
func (m *MemoryStore) AddBatch(nodes []*basetypes.Node, edges []*basetypes.Edge) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, n := range nodes {
		if n != nil {
			m.addNodeLocked(n)
		}
	}
	for _, e := range edges {
		if e != nil {
			m.addEdgeLocked(e)
		}
	}
}

// AddEdge 新增或覆盖单条边，同时维护出边、入边索引。
func (m *MemoryStore) AddEdge(e *basetypes.Edge) {
	if e == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addEdgeLocked(e)
}

// addEdgeLocked AddEdge 核心实现，调用方必须已持有写锁。
func (m *MemoryStore) addEdgeLocked(e *basetypes.Edge) {
	m.outEdges[e.From] = upsertEdgeByTarget(m.outEdges[e.From], e)
	m.inEdges[e.To] = upsertEdgeBySource(m.inEdges[e.To], e)
}

// RemoveEdge 删除指定来源、目标、类型的边。
func (m *MemoryStore) RemoveEdge(from, to string, kind basetypes.EdgeKind) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	removedOut, outEdges := removeEdgeFromSlice(m.outEdges[from], to, kind, true)
	removedIn, inEdges := removeEdgeFromSlice(m.inEdges[to], from, kind, false)
	if !removedOut || !removedIn {
		return false
	}
	m.outEdges[from] = outEdges
	m.inEdges[to] = inEdges
	return true
}

// ReindexEdge 单条边目标节点发生变更时，同步更新入边索引。
func (m *MemoryStore) ReindexEdge(e *basetypes.Edge, oldTo string) {
	if e == nil || oldTo == e.To {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	m.inEdges[oldTo] = removeEdgeFromSliceBySourceKind(m.inEdges[oldTo], e.From, e.Kind)
	m.inEdges[e.To] = upsertEdgeBySource(m.inEdges[e.To], e)
}

// SetEdgeProvenance 更新边的来源标识。
func (m *MemoryStore) SetEdgeProvenance(e *basetypes.Edge, newOrigin string) bool {
	if e == nil || e.Origin == newOrigin {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	e.Origin = newOrigin
	return true
}

// GetOutEdges 查询指定节点的所有出边。
func (m *MemoryStore) GetOutEdges(nodeID string) []*basetypes.Edge {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyEdges(m.outEdges[nodeID])
}

// GetInEdges 查询指定节点的所有入边。
func (m *MemoryStore) GetInEdges(nodeID string) []*basetypes.Edge {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyEdges(m.inEdges[nodeID])
}

// AllNodes 获取全局所有节点。
func (m *MemoryStore) AllNodes() []*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*basetypes.Node, 0, len(m.nodes))
	for _, n := range m.nodes {
		if n != nil {
			out = append(out, n)
		}
	}
	return out
}

// AllEdges 获取全局所有边。
func (m *MemoryStore) AllEdges() []*basetypes.Edge {
	m.mu.RLock()
	defer m.mu.RUnlock()
	seen := make(map[*basetypes.Edge]struct{}, len(m.outEdges))
	out := make([]*basetypes.Edge, 0)
	for _, edges := range m.outEdges {
		for _, e := range edges {
			if e == nil {
				continue
			}
			if _, ok := seen[e]; ok {
				continue
			}
			seen[e] = struct{}{}
			out = append(out, e)
		}
	}
	return out
}

// GetFileNodes 获取指定文件内的所有节点。
func (m *MemoryStore) GetFileNodes(filePath string) []*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyNodes(m.nodesByFile[filePath])
}

// GetRepoNodes 获取指定仓库前缀下的所有节点。
func (m *MemoryStore) GetRepoNodes(repoPrefix string) []*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyNodes(m.nodesByRepo[repoPrefix])
}

// FindNodesByName 根据短名称查找所有同名节点。
func (m *MemoryStore) FindNodesByName(name string) []*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyNodes(m.nodesByName[name])
}

// FindNodesByNameInRepo 在指定仓库内根据名称查找节点。
// 若 repoPrefix 为空则等同于 FindNodesByName。
func (m *MemoryStore) FindNodesByNameInRepo(name, repoPrefix string) []*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	all := m.nodesByName[name]
	if repoPrefix == "" {
		return copyNodes(all)
	}
	out := make([]*basetypes.Node, 0, len(all))
	for _, n := range all {
		if n.RepoPrefix == "" || n.RepoPrefix == repoPrefix {
			out = append(out, n)
		}
	}
	return out
}

// GetNodeByQualName 根据完整限定名查询节点。
func (m *MemoryStore) GetNodeByQualName(qualName string) *basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.nodesByQual[qualName]
}

// GetNodesByIDs 批量根据 ID 查询节点。
func (m *MemoryStore) GetNodesByIDs(ids []string) map[string]*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]*basetypes.Node, len(ids))
	for _, id := range ids {
		if n, ok := m.nodes[id]; ok && n != nil {
			out[id] = n
		}
	}
	return out
}

// NodesByKind 按节点类型迭代所有匹配的节点。
func (m *MemoryStore) NodesByKind(kind basetypes.NodeKind) iter.Seq[*basetypes.Node] {
	return func(yield func(*basetypes.Node) bool) {
		for _, n := range m.AllNodes() {
			if n != nil && n.Kind == kind {
				if !yield(n) {
					return
				}
			}
		}
	}
}

// EdgesByKind 按边类型迭代所有匹配的边。
func (m *MemoryStore) EdgesByKind(kind basetypes.EdgeKind) iter.Seq[*basetypes.Edge] {
	return func(yield func(*basetypes.Edge) bool) {
		for _, e := range m.AllEdges() {
			if e != nil && e.Kind == kind {
				if !yield(e) {
					return
				}
			}
		}
	}
}

// NodeCount 获取全局节点总数。
func (m *MemoryStore) NodeCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.nodes)
}

// ResolveMutex 返回解析专用互斥锁。
func (m *MemoryStore) ResolveMutex() *sync.Mutex {
	return &m.resolveMu
}
