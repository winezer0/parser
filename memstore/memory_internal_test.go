package memstore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestMemoryStore_SnapshotAndClone 验证快照与深拷贝的正确性。
func TestMemoryStore_SnapshotAndClone(t *testing.T) {
	original := NewMemoryStore(
		[]*basetypes.Node{testNodeA()},
		[]*basetypes.Edge{testEdgeAB()},
	)

	t.Run("snapshot preserves data", func(t *testing.T) {
		nodes, edges := original.Snapshot()
		assert.Len(t, nodes, 1)
		assert.Len(t, edges, 1)
	})

	t.Run("clone is independent", func(t *testing.T) {
		cloned := original.Clone()
		assert.Equal(t, original.NodeCount(), cloned.NodeCount())

		// Mutate clone node should not affect original.
		clonedNode := cloned.GetNode(testNodeIDA)
		require.NotNil(t, clonedNode)
		clonedNode.Name = "Mutated"
		assert.Equal(t, "A", original.GetNode(testNodeIDA).Name)
	})

	t.Run("clone nil helpers", func(t *testing.T) {
		assert.Nil(t, cloneNode(nil))
		assert.Nil(t, cloneEdge(nil))
	})
}

// TestMemoryStore_NodesByKindEarlyTermination 验证 NodesByKind 迭代器提前终止。
func TestMemoryStore_NodesByKindEarlyTermination(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)
	count := 0
	for n := range m.NodesByKind(basetypes.KindFunction) {
		_ = n
		count++
		break
	}
	assert.Equal(t, 1, count)
}

// TestMemoryStore_EdgesByKindEarlyTermination 验证 EdgesByKind 迭代器提前终止。
func TestMemoryStore_EdgesByKindEarlyTermination(t *testing.T) {
	m := NewMemoryStore(
		[]*basetypes.Node{testNodeA(), testNodeB()},
		[]*basetypes.Edge{testEdgeAB(), testEdgeBA()},
	)
	count := 0
	for e := range m.EdgesByKind(basetypes.EdgeCalls) {
		_ = e
		count++
		break
	}
	assert.Equal(t, 1, count)
}

// TestMemoryStore_AllEdgesSkipsNil 验证 AllEdges 过滤 nil 边。
func TestMemoryStore_AllEdgesSkipsNil(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)
	m.mu.Lock()
	m.outEdges[testNodeIDA] = append(m.outEdges[testNodeIDA], nil)
	m.mu.Unlock()
	assert.Len(t, m.AllEdges(), 0)
}

// TestMemoryStore_SnapshotSkipsNilEdge 验证 Snapshot 过滤 nil 边。
func TestMemoryStore_SnapshotSkipsNilEdge(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA()}, nil)
	m.mu.Lock()
	m.outEdges[testNodeIDA] = append(m.outEdges[testNodeIDA], nil)
	m.mu.Unlock()
	nodes, edges := m.Snapshot()
	assert.Len(t, nodes, 1)
	assert.Len(t, edges, 0)
}

// TestMemoryStore_CloneWithMeta 验证 Meta 字段在深拷贝中独立。
func TestMemoryStore_CloneWithMeta(t *testing.T) {
	node := testNodeA()
	node.Meta = map[string]any{"key": "value"}
	edge := testEdgeAB()
	edge.Meta = map[string]any{"edge_key": 42}
	original := NewMemoryStore([]*basetypes.Node{node}, []*basetypes.Edge{edge})
	cloned := original.Clone()

	clonedNode := cloned.GetNode(testNodeIDA)
	require.NotNil(t, clonedNode)
	clonedNode.Meta[basetypes.MetaKey] = "mutated"
	assert.Equal(t, "value", original.GetNode(testNodeIDA).Meta[basetypes.MetaKey])
}

// TestMemoryStore_HelperNilBranches 验证内部 helper 在索引含 nil 时行为正确。
func TestMemoryStore_HelperNilBranches(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA()}, nil)

	// Force a nil node into the by-name index to exercise removeNodeFromSlice nil branch.
	m.mu.Lock()
	m.nodesByName["A"] = append(m.nodesByName["A"], nil)
	m.mu.Unlock()

	updated := *testNodeA()
	updated.Name = "A2"
	m.AddNode(&updated)
	assert.Len(t, m.FindNodesByName("A2"), 1)
}

// TestMemoryStore_HelperSliceRemoval 直接调用内部 helper 函数验证切片删除逻辑。
func TestMemoryStore_HelperSliceRemoval(t *testing.T) {
	a, b := testNodeA(), testNodeB()
	nodes := []*basetypes.Node{a, nil, b}
	filtered := removeNodeFromSlice(nodes, a.ID)
	assert.Len(t, filtered, 1)
	assert.Equal(t, b.ID, filtered[0].ID)

	edge := testEdgeAB()
	edgesWithNil := []*basetypes.Edge{edge, nil}
	removed, rest := removeEdgeFromSlice(edgesWithNil, edge.To, edge.Kind, true)
	assert.True(t, removed)
	assert.Len(t, rest, 1)
	assert.Nil(t, rest[0])

	edgesToKeep := []*basetypes.Edge{edge, nil}
	kept := removeEdgeFromSliceBySourceKind(edgesToKeep, "missing", edge.Kind)
	assert.Len(t, kept, 1)
	assert.Equal(t, edge.From, kept[0].From)

	// Exercise fromOrTo=false branch in removeEdgeFromSlice.
	edgesForFrom := []*basetypes.Edge{edge, nil}
	removed, rest = removeEdgeFromSlice(edgesForFrom, edge.From, edge.Kind, false)
	assert.True(t, removed)
	assert.Len(t, rest, 1)
}
