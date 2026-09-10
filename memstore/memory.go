package memstore

import (
	"context"
	"iter"
	"sync"

	"github.com/winezer0/parser/basetypes"
)

// MemoryStore is the in-memory implementation of Store, used when external users
// provide nodes/edges directly. Built on simple map indexes without depending on
// the graph_memory package, avoiding circular dependencies.
type MemoryStore struct {
	nodes       map[string]*basetypes.Node
	nodesByFile map[string][]*basetypes.Node
	nodesByName map[string][]*basetypes.Node
	nodesByRepo map[string][]*basetypes.Node
	nodesByQual map[string]*basetypes.Node
	outEdges    map[string][]*basetypes.Edge
	inEdges     map[string][]*basetypes.Edge
	mu          sync.RWMutex
	resolveOnce sync.Once
	resolveGate chan struct{}
}

// New creates a brand new empty memory store instance.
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

// NewMemoryStore creates a memory store from node and edge slices, building all indexes.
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

// GetNode retrieves a single node by ID.
func (m *MemoryStore) getNode(id string) *basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.nodes[id]
}

// AddNode adds or overwrites a single node and maintains secondary indexes.
func (m *MemoryStore) AddNode(n *basetypes.Node) {
	if n == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addNodeLocked(n)
}

// addNodeLocked is the core implementation of AddNode; the caller must hold the write lock.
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

// removeNodeIndexesLocked removes a node from all secondary indexes.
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

// AddBatch adds multiple nodes and edges in a batch.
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

// AddEdge adds or overwrites a single edge, maintaining both outgoing and incoming edge indexes.
func (m *MemoryStore) AddEdge(e *basetypes.Edge) {
	if e == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addEdgeLocked(e)
}

// addEdgeLocked is the core implementation of AddEdge; the caller must hold the write lock.
func (m *MemoryStore) addEdgeLocked(e *basetypes.Edge) {
	e.NormalizeEdge()
	m.outEdges[e.From] = upsertEdgeByTarget(m.outEdges[e.From], e)
	m.inEdges[e.To] = upsertEdgeBySource(m.inEdges[e.To], e)
}

// RemoveEdge deletes the edge matching the given source, target, and kind.
// RemoveEdge removes every edge matching the endpoint and kind relation.
func (m *MemoryStore) RemoveEdge(from, to string, kind basetypes.EdgeKind) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	removed := false
	for {
		matched, edges := removeEdgeFromSlice(m.outEdges[from], to, kind, true)
		m.outEdges[from] = edges
		if !matched {
			break
		}
		removed = true
	}
	for {
		matched, edges := removeEdgeFromSlice(m.inEdges[to], from, kind, false)
		m.inEdges[to] = edges
		if !matched {
			break
		}
	}
	return removed
}

// RemoveEdgesByKey removes exact edge identities from both adjacency indexes.
func (m *MemoryStore) RemoveEdgesByKey(keys []basetypes.EdgeKey) int {
	if len(keys) == 0 {
		return 0
	}
	wanted := make(map[basetypes.EdgeKey]struct{}, len(keys))
	for _, key := range keys {
		wanted[key] = struct{}{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	removed := 0
	for nodeID, edges := range m.outEdges {
		kept := edges[:0]
		for _, edge := range edges {
			if _, exists := wanted[basetypes.EdgeKeyOf(edge)]; exists {
				removed++
				continue
			}
			kept = append(kept, edge)
		}
		m.outEdges[nodeID] = kept
	}
	for nodeID, edges := range m.inEdges {
		kept := edges[:0]
		for _, edge := range edges {
			if _, exists := wanted[basetypes.EdgeKeyOf(edge)]; !exists {
				kept = append(kept, edge)
			}
		}
		m.inEdges[nodeID] = kept
	}
	return removed
}

// ReindexEdgeByKey updates both adjacency indexes using the edge identity captured before mutation.
func (m *MemoryStore) ReindexEdgeByKey(oldKey basetypes.EdgeKey, e *basetypes.Edge) {
	if e == nil || oldKey == basetypes.EdgeKeyOf(e) {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	_, oldOut := removeReindexedEdgeFromSlice(m.outEdges[oldKey.From], oldKey, e)
	_, oldIn := removeReindexedEdgeFromSlice(m.inEdges[oldKey.To], oldKey, e)
	m.outEdges[oldKey.From] = oldOut
	m.inEdges[oldKey.To] = oldIn
	m.outEdges[e.From] = upsertEdgeByTarget(m.outEdges[e.From], e)
	m.inEdges[e.To] = upsertEdgeBySource(m.inEdges[e.To], e)
}

// SetEdgeProvenance updates the provenance identifier of an edge.
func (m *MemoryStore) SetEdgeProvenance(e *basetypes.Edge, newOrigin string) bool {
	if e == nil || e.Origin == newOrigin {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	e.Origin = newOrigin
	return true
}

// PersistEdgeAttributes persists mutable attributes of an existing edge.
// MemoryStore stores edge pointers directly, so caller mutations are immediately visible.
func (m *MemoryStore) PersistEdgeAttributes(e *basetypes.Edge) {
}

// GetOutEdges retrieves all outgoing edges of the given node.
func (m *MemoryStore) getOutEdges(nodeID string) []*basetypes.Edge {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyEdges(m.outEdges[nodeID])
}

// GetInEdges retrieves all incoming edges of the given node.
func (m *MemoryStore) getInEdges(nodeID string) []*basetypes.Edge {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyEdges(m.inEdges[nodeID])
}

// AllNodes retrieves all nodes in the store.
func (m *MemoryStore) allNodes() []*basetypes.Node {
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

// AllEdges retrieves all edges in the store.
func (m *MemoryStore) allEdges() []*basetypes.Edge {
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

// GetFileNodes retrieves all nodes belonging to the given file.
func (m *MemoryStore) getFileNodes(filePath string) []*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyNodes(m.nodesByFile[filePath])
}

// GetRepoNodes retrieves all nodes under the given repository prefix.
func (m *MemoryStore) getRepoNodes(repoPrefix string) []*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyNodes(m.nodesByRepo[repoPrefix])
}

// FindNodesByName finds all nodes matching the given short name.
func (m *MemoryStore) findNodesByName(name string) []*basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyNodes(m.nodesByName[name])
}

// FindNodesByNameInRepo finds nodes by name within a given repository.
// If repoPrefix is empty, it behaves identically to FindNodesByName.
func (m *MemoryStore) findNodesByNameInRepo(name, repoPrefix string) []*basetypes.Node {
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

// GetNodeByQualName retrieves the node with the given qualified name.
func (m *MemoryStore) getNodeByQualName(qualName string) *basetypes.Node {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.nodesByQual[qualName]
}

// GetNodesByIDs retrieves multiple nodes by their IDs.
func (m *MemoryStore) getNodesByIDs(ids []string) map[string]*basetypes.Node {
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

// NodesByKind iterates over all nodes of the given kind.
func (m *MemoryStore) nodesByKind(kind basetypes.NodeKind) iter.Seq[*basetypes.Node] {
	return func(yield func(*basetypes.Node) bool) {
		for _, n := range m.allNodes() {
			if n != nil && n.Kind == kind {
				if !yield(n) {
					return
				}
			}
		}
	}
}

// EdgesByKind iterates over all edges of the given kind.
func (m *MemoryStore) edgesByKind(kind basetypes.EdgeKind) iter.Seq[*basetypes.Edge] {
	return func(yield func(*basetypes.Edge) bool) {
		for _, e := range m.allEdges() {
			if e != nil && e.Kind == kind {
				if !yield(e) {
					return
				}
			}
		}
	}
}

// NodeCount returns the total number of nodes in the store.
func (m *MemoryStore) nodeCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.nodes)
}

// AcquireResolution waits for exclusive resolution ownership.
func (m *MemoryStore) AcquireResolution(ctx context.Context) (func(), error) {
	if ctx == nil {
		ctx = context.Background()
	}
	m.resolveOnce.Do(func() {
		m.resolveGate = make(chan struct{}, 1)
		m.resolveGate <- struct{}{}
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-m.resolveGate:
		var once sync.Once
		return func() { once.Do(func() { m.resolveGate <- struct{}{} }) }, nil
	}
}
