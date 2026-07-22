package memstore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestMemoryStore_SnapshotAndClone verifies the correctness of snapshot and deep clone operations.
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

// TestMemoryStore_NodesByKindEarlyTermination verifies that the NodesByKind iterator can be terminated early.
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

// TestMemoryStore_EdgesByKindEarlyTermination verifies that the EdgesByKind iterator can be terminated early.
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

// TestMemoryStore_AllEdgesSkipsNil verifies that AllEdges skips nil edges.
func TestMemoryStore_AllEdgesSkipsNil(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)
	m.mu.Lock()
	m.outEdges[testNodeIDA] = append(m.outEdges[testNodeIDA], nil)
	m.mu.Unlock()
	assert.Len(t, m.AllEdges(), 0)
}

// TestMemoryStore_SnapshotSkipsNilEdge verifies that Snapshot skips nil edges.
func TestMemoryStore_SnapshotSkipsNilEdge(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA()}, nil)
	m.mu.Lock()
	m.outEdges[testNodeIDA] = append(m.outEdges[testNodeIDA], nil)
	m.mu.Unlock()
	nodes, edges := m.Snapshot()
	assert.Len(t, nodes, 1)
	assert.Len(t, edges, 0)
}

// TestMemoryStore_CloneWithMeta verifies that Meta fields are independent after a deep clone.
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

// TestMemoryStore_HelperNilBranches verifies that internal helpers behave correctly when indexes contain nil entries.
func TestMemoryStore_HelperNilBranches(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA()}, nil)

		// Force a nil node into the by-name index to exercise the nil branch of removeNodeFromSlice.
	m.mu.Lock()
	m.nodesByName["A"] = append(m.nodesByName["A"], nil)
	m.mu.Unlock()

	updated := *testNodeA()
	updated.Name = "A2"
	m.AddNode(&updated)
	assert.Len(t, m.FindNodesByName("A2"), 1)
}

// TestMemoryStore_HelperSliceRemoval directly calls internal helper functions to verify slice removal logic.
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

		// Exercise the fromOrTo=false branch in removeEdgeFromSlice.
	edgesForFrom := []*basetypes.Edge{edge, nil}
	removed, rest = removeEdgeFromSlice(edgesForFrom, edge.From, edge.Kind, false)
	assert.True(t, removed)
	assert.Len(t, rest, 1)
}
