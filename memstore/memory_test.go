package memstore

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

const (
	testFileA = "src/a.go"
	testFileB = "src/b.go"
	testRepo  = "repo1"
)

var (
	testNodeIDA = basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "A", FilePath: testFileA, Language: basetypes.LanguageGo, IsResolved: true}.ToNodeID()
	testNodeIDB = basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "B", FilePath: testFileB, Language: basetypes.LanguageGo, IsResolved: true}.ToNodeID()
	testNodeIDC = basetypes.ToNode{NodeKind: basetypes.KindType, Name: "C", FilePath: testFileB, Language: basetypes.LanguageGo, IsResolved: true}.ToNodeID()
)

func testNodeA() *basetypes.Node {
	return &basetypes.Node{
		ID:         testNodeIDA,
		Kind:       basetypes.KindFunction,
		Name:       "A",
		QualName:   "pkg.A",
		FilePath:   testFileA,
		StartLine:  1,
		EndLine:    10,
		Language:   "go",
		RepoPrefix: testRepo,
	}
}

func testNodeB() *basetypes.Node {
	return &basetypes.Node{
		ID:         testNodeIDB,
		Kind:       basetypes.KindFunction,
		Name:       "B",
		QualName:   "pkg.B",
		FilePath:   testFileB,
		StartLine:  5,
		EndLine:    15,
		Language:   "go",
		RepoPrefix: testRepo,
	}
}

func testNodeC() *basetypes.Node {
	return &basetypes.Node{
		ID:       testNodeIDC,
		Kind:     basetypes.KindType,
		Name:     "C",
		FilePath: testFileB,
		Language: "go",
	}
}

func testEdgeAB() *basetypes.Edge {
	return &basetypes.Edge{
		From:       testNodeIDA,
		To:         testNodeIDB,
		Kind:       basetypes.EdgeCalls,
		SourceFile: testFileA,
		Line:       3,
		Origin:     basetypes.OriginASTResolved,
	}
}

func testEdgeBA() *basetypes.Edge {
	return &basetypes.Edge{
		From:       testNodeIDB,
		To:         testNodeIDA,
		Kind:       basetypes.EdgeReferences,
		SourceFile: testFileB,
		Line:       6,
	}
}

func TestNewMemoryStore(t *testing.T) {
	tests := []struct {
		name      string
		nodes     []*basetypes.Node
		edges     []*basetypes.Edge
		wantNodes int
		wantEdges int
	}{
		{
			name:      "empty store",
			wantNodes: 0,
			wantEdges: 0,
		},
		{
			name:      "nodes and edges",
			nodes:     []*basetypes.Node{testNodeA(), testNodeB()},
			edges:     []*basetypes.Edge{testEdgeAB()},
			wantNodes: 2,
			wantEdges: 1,
		},
		{
			name:      "nil entries are skipped",
			nodes:     []*basetypes.Node{testNodeA(), nil, testNodeB()},
			edges:     []*basetypes.Edge{testEdgeAB(), nil},
			wantNodes: 2,
			wantEdges: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMemoryStore(tt.nodes, tt.edges)
			assert.Equal(t, tt.wantNodes, m.nodeCount())
			assert.Len(t, m.allEdges(), tt.wantEdges)
		})
	}
}

func TestMemoryStore_GetNode(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA()}, nil)

	t.Run("existing node", func(t *testing.T) {
		n := m.getNode(testNodeIDA)
		require.NotNil(t, n)
		assert.Equal(t, "A", n.Name)
	})

	t.Run("missing node returns nil", func(t *testing.T) {
		assert.Nil(t, m.getNode("missing"))
	})
}

func TestMemoryStore_AddNode(t *testing.T) {
	m := NewMemoryStore(nil, nil)

	t.Run("add and retrieve node", func(t *testing.T) {
		m.AddNode(testNodeA())
		assert.Equal(t, 1, m.nodeCount())
		assert.NotNil(t, m.getNode(testNodeIDA))
	})

	t.Run("nil node is ignored", func(t *testing.T) {
		m.AddNode(nil)
		assert.Equal(t, 1, m.nodeCount())
	})

	t.Run("overwrite updates indexes", func(t *testing.T) {
		a := testNodeA()
		m.AddNode(a)
		updated := *a
		updated.Name = "A2"
		updated.QualName = "pkg.A2"
		updated.FilePath = testFileB
		m.AddNode(&updated)

		assert.Equal(t, 1, m.nodeCount())
		assert.Len(t, m.findNodesByName("A"), 0)
		assert.Len(t, m.findNodesByName("A2"), 1)
		assert.Len(t, m.getFileNodes(testFileA), 0)
		assert.Len(t, m.getFileNodes(testFileB), 1)
	})
}

func TestMemoryStore_AddEdge(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)

	t.Run("add edge updates both indexes", func(t *testing.T) {
		m.AddEdge(testEdgeAB())
		assert.Len(t, m.getOutEdges(testNodeIDA), 1)
		assert.Len(t, m.getInEdges(testNodeIDB), 1)
	})

	t.Run("different position appends", func(t *testing.T) {
		e := testEdgeAB()
		e.Line = 99
		m.AddEdge(e)
		edges := m.getOutEdges(testNodeIDA)
		require.Len(t, edges, 2)
		assert.Equal(t, 99, edges[1].Line)
	})

	t.Run("nil edge is ignored", func(t *testing.T) {
		before := len(m.allEdges())
		m.AddEdge(nil)
		assert.Equal(t, before, len(m.allEdges()))
	})
}

func TestMemoryStore_RemoveEdge(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, []*basetypes.Edge{testEdgeAB()})

	t.Run("remove existing edge", func(t *testing.T) {
		second := testEdgeAB()
		second.Line++
		m.AddEdge(second)
		ok := m.RemoveEdge(testNodeIDA, testNodeIDB, basetypes.EdgeCalls)
		assert.True(t, ok)
		assert.Len(t, m.getOutEdges(testNodeIDA), 0)
		assert.Len(t, m.getInEdges(testNodeIDB), 0)
	})

	t.Run("remove missing edge returns false", func(t *testing.T) {
		ok := m.RemoveEdge(testNodeIDA, testNodeIDB, basetypes.EdgeCalls)
		assert.False(t, ok)
	})
}

func TestMemoryStore_ReindexEdgeByKey(t *testing.T) {
	a, b, c := testNodeA(), testNodeB(), testNodeC()
	edge := testEdgeAB()
	m := NewMemoryStore([]*basetypes.Node{a, b, c}, []*basetypes.Edge{edge})

	t.Run("reindex updates in-edges", func(t *testing.T) {
		oldKey := basetypes.EdgeKeyOf(edge)
		edge.To = testNodeIDC
		edge.SourceFile = "src/c.go"
		edge.Line = 99
		m.ReindexEdgeByKey(oldKey, edge)
		assert.Len(t, m.getInEdges(testNodeIDB), 0)
		assert.Len(t, m.getInEdges(testNodeIDC), 1)
	})

	t.Run("same old and new target is no-op", func(t *testing.T) {
		before := len(m.getInEdges(testNodeIDC))
		m.ReindexEdgeByKey(basetypes.EdgeKeyOf(edge), edge)
		assert.Equal(t, before, len(m.getInEdges(testNodeIDC)))
	})
}

func TestMemoryStore_SetEdgeProvenance(t *testing.T) {
	edge := testEdgeAB()
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, []*basetypes.Edge{edge})

	t.Run("change origin returns true", func(t *testing.T) {
		changed := m.SetEdgeProvenance(edge, basetypes.OriginLSPResolved)
		assert.True(t, changed)
		assert.Equal(t, basetypes.OriginLSPResolved, edge.Origin)
	})

	t.Run("same origin returns false", func(t *testing.T) {
		changed := m.SetEdgeProvenance(edge, basetypes.OriginLSPResolved)
		assert.False(t, changed)
	})

	t.Run("nil edge returns false", func(t *testing.T) {
		changed := m.SetEdgeProvenance(nil, basetypes.OriginLSPResolved)
		assert.False(t, changed)
	})
}

func TestMemoryStore_PersistEdgeAttributes(t *testing.T) {
	edge := testEdgeAB()
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, []*basetypes.Edge{edge})

	t.Run("edge attribute changes are already visible", func(t *testing.T) {
		edge.Origin = basetypes.OriginLSPResolved
		edge.Meta = map[string]any{basetypes.MetaSemanticSource: "unit-test"}

		m.PersistEdgeAttributes(edge)

		edges := m.getOutEdges(testNodeIDA)
		require.Len(t, edges, 1)
		assert.Equal(t, basetypes.OriginLSPResolved, edges[0].Origin)
		assert.Equal(t, "unit-test", edges[0].Meta[basetypes.MetaSemanticSource])
	})

	t.Run("nil edge is no-op", func(t *testing.T) {
		m.PersistEdgeAttributes(nil)
		assert.Len(t, m.allEdges(), 1)
	})
}

func TestMemoryStore_FileAndRepoIndexes(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB(), testNodeC()}, nil)

	t.Run("file nodes", func(t *testing.T) {
		assert.Len(t, m.getFileNodes(testFileA), 1)
		assert.Len(t, m.getFileNodes(testFileB), 2)
		assert.Len(t, m.getFileNodes("missing"), 0)
	})

	t.Run("repo nodes", func(t *testing.T) {
		assert.Len(t, m.getRepoNodes(testRepo), 2)
		assert.Len(t, m.getRepoNodes("missing"), 0)
	})
}

func TestMemoryStore_NameAndQualQueries(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)

	t.Run("find by name", func(t *testing.T) {
		assert.Len(t, m.findNodesByName("A"), 1)
		assert.Len(t, m.findNodesByName("B"), 1)
		assert.Len(t, m.findNodesByName("missing"), 0)
	})

	t.Run("find by name in repo", func(t *testing.T) {
		assert.Len(t, m.findNodesByNameInRepo("A", testRepo), 1)
		assert.Len(t, m.findNodesByNameInRepo("A", "other"), 0)
		assert.Len(t, m.findNodesByNameInRepo("A", ""), 1)
	})

	t.Run("find by qual name", func(t *testing.T) {
		assert.NotNil(t, m.getNodeByQualName("pkg.A"))
		assert.Nil(t, m.getNodeByQualName("missing"))
	})
}

func TestMemoryStore_GetNodesByIDs(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)
	result := m.getNodesByIDs([]string{testNodeIDA, "missing", testNodeIDB})
	assert.Len(t, result, 2)
	assert.Contains(t, result, testNodeIDA)
	assert.Contains(t, result, testNodeIDB)
}

func TestMemoryStore_NodesByKind(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB(), testNodeC()}, nil)

	count := 0
	for range m.nodesByKind(basetypes.KindFunction) {
		count++
	}
	assert.Equal(t, 2, count)

	count = 0
	for range m.nodesByKind(basetypes.KindType) {
		count++
	}
	assert.Equal(t, 1, count)
}

func TestMemoryStore_EdgesByKind(t *testing.T) {
	m := NewMemoryStore(
		[]*basetypes.Node{testNodeA(), testNodeB()},
		[]*basetypes.Edge{testEdgeAB(), testEdgeBA()},
	)

	count := 0
	for range m.edgesByKind(basetypes.EdgeCalls) {
		count++
	}
	assert.Equal(t, 1, count)
}

func TestMemoryStore_AllEdgesAvoidsDuplicates(t *testing.T) {
	m := NewMemoryStore(
		[]*basetypes.Node{testNodeA(), testNodeB()},
		[]*basetypes.Edge{testEdgeAB()},
	)
	assert.Len(t, m.allEdges(), 1)
}

func TestMemoryStore_AcquireResolution(t *testing.T) {
	m := NewMemoryStore(nil, nil)
	release, err := m.AcquireResolution(context.Background())
	require.NoError(t, err)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = m.AcquireResolution(canceled)
	assert.ErrorIs(t, err, context.Canceled)
	release()
}

func TestMemoryStore_AddBatch(t *testing.T) {
	m := NewMemoryStore(nil, nil)
	m.AddBatch(
		[]*basetypes.Node{testNodeA(), testNodeB()},
		[]*basetypes.Edge{testEdgeAB()},
	)
	assert.Equal(t, 2, m.nodeCount())
	assert.Len(t, m.allEdges(), 1)

	// AddBatch with nil entries is a no-op.
	beforeNodes := m.nodeCount()
	beforeEdges := len(m.allEdges())
	m.AddBatch(nil, nil)
	assert.Equal(t, beforeNodes, m.nodeCount())
	assert.Equal(t, beforeEdges, len(m.allEdges()))
}
