package memstore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

const (
	testFileA   = "src/a.go"
	testFileB   = "src/b.go"
	testRepo    = "repo1"
	testNodeIDA = "a.go::A"
	testNodeIDB = "b.go::B"
	testNodeIDC = "b.go::C"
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
			assert.Equal(t, tt.wantNodes, m.NodeCount())
			assert.Len(t, m.AllEdges(), tt.wantEdges)
		})
	}
}

func TestMemoryStore_GetNode(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA()}, nil)

	t.Run("existing node", func(t *testing.T) {
		n := m.GetNode(testNodeIDA)
		require.NotNil(t, n)
		assert.Equal(t, "A", n.Name)
	})

	t.Run("missing node returns nil", func(t *testing.T) {
		assert.Nil(t, m.GetNode("missing"))
	})
}

func TestMemoryStore_AddNode(t *testing.T) {
	m := NewMemoryStore(nil, nil)

	t.Run("add and retrieve node", func(t *testing.T) {
		m.AddNode(testNodeA())
		assert.Equal(t, 1, m.NodeCount())
		assert.NotNil(t, m.GetNode(testNodeIDA))
	})

	t.Run("nil node is ignored", func(t *testing.T) {
		m.AddNode(nil)
		assert.Equal(t, 1, m.NodeCount())
	})

	t.Run("overwrite updates indexes", func(t *testing.T) {
		a := testNodeA()
		m.AddNode(a)
		updated := *a
		updated.Name = "A2"
		updated.QualName = "pkg.A2"
		updated.FilePath = testFileB
		m.AddNode(&updated)

		assert.Equal(t, 1, m.NodeCount())
		assert.Len(t, m.FindNodesByName("A"), 0)
		assert.Len(t, m.FindNodesByName("A2"), 1)
		assert.Len(t, m.GetFileNodes(testFileA), 0)
		assert.Len(t, m.GetFileNodes(testFileB), 1)
	})
}

func TestMemoryStore_AddEdge(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)

	t.Run("add edge updates both indexes", func(t *testing.T) {
		m.AddEdge(testEdgeAB())
		assert.Len(t, m.GetOutEdges(testNodeIDA), 1)
		assert.Len(t, m.GetInEdges(testNodeIDB), 1)
	})

	t.Run("same edge key overwrites", func(t *testing.T) {
		e := testEdgeAB()
		e.Line = 99
		m.AddEdge(e)
		edges := m.GetOutEdges(testNodeIDA)
		require.Len(t, edges, 1)
		assert.Equal(t, 99, edges[0].Line)
	})

	t.Run("nil edge is ignored", func(t *testing.T) {
		before := len(m.AllEdges())
		m.AddEdge(nil)
		assert.Equal(t, before, len(m.AllEdges()))
	})
}

func TestMemoryStore_RemoveEdge(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, []*basetypes.Edge{testEdgeAB()})

	t.Run("remove existing edge", func(t *testing.T) {
		ok := m.RemoveEdge(testNodeIDA, testNodeIDB, basetypes.EdgeCalls)
		assert.True(t, ok)
		assert.Len(t, m.GetOutEdges(testNodeIDA), 0)
		assert.Len(t, m.GetInEdges(testNodeIDB), 0)
	})

	t.Run("remove missing edge returns false", func(t *testing.T) {
		ok := m.RemoveEdge(testNodeIDA, testNodeIDB, basetypes.EdgeCalls)
		assert.False(t, ok)
	})
}

func TestMemoryStore_ReindexEdge(t *testing.T) {
	a, b, c := testNodeA(), testNodeB(), testNodeC()
	edge := testEdgeAB()
	m := NewMemoryStore([]*basetypes.Node{a, b, c}, []*basetypes.Edge{edge})

	t.Run("reindex updates in-edges", func(t *testing.T) {
		edge.To = testNodeIDC
		m.ReindexEdge(edge, testNodeIDB)
		assert.Len(t, m.GetInEdges(testNodeIDB), 0)
		assert.Len(t, m.GetInEdges(testNodeIDC), 1)
	})

	t.Run("same old and new target is no-op", func(t *testing.T) {
		before := len(m.GetInEdges(testNodeIDC))
		m.ReindexEdge(edge, testNodeIDC)
		assert.Equal(t, before, len(m.GetInEdges(testNodeIDC)))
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
		edge.Confidence = 1.0
		edge.ConfidenceLabel = basetypes.ConfLabelExtracted
		edge.Meta = map[string]any{basetypes.MetaSemanticSource: "unit-test"}

		m.PersistEdgeAttributes(edge)

		edges := m.GetOutEdges(testNodeIDA)
		require.Len(t, edges, 1)
		assert.Equal(t, 1.0, edges[0].Confidence)
		assert.Equal(t, basetypes.ConfLabelExtracted, edges[0].ConfidenceLabel)
		assert.Equal(t, "unit-test", edges[0].Meta[basetypes.MetaSemanticSource])
	})

	t.Run("nil edge is no-op", func(t *testing.T) {
		m.PersistEdgeAttributes(nil)
		assert.Len(t, m.AllEdges(), 1)
	})
}

func TestMemoryStore_FileAndRepoIndexes(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB(), testNodeC()}, nil)

	t.Run("file nodes", func(t *testing.T) {
		assert.Len(t, m.GetFileNodes(testFileA), 1)
		assert.Len(t, m.GetFileNodes(testFileB), 2)
		assert.Len(t, m.GetFileNodes("missing"), 0)
	})

	t.Run("repo nodes", func(t *testing.T) {
		assert.Len(t, m.GetRepoNodes(testRepo), 2)
		assert.Len(t, m.GetRepoNodes("missing"), 0)
	})
}

func TestMemoryStore_NameAndQualQueries(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)

	t.Run("find by name", func(t *testing.T) {
		assert.Len(t, m.FindNodesByName("A"), 1)
		assert.Len(t, m.FindNodesByName("B"), 1)
		assert.Len(t, m.FindNodesByName("missing"), 0)
	})

	t.Run("find by name in repo", func(t *testing.T) {
		assert.Len(t, m.FindNodesByNameInRepo("A", testRepo), 1)
		assert.Len(t, m.FindNodesByNameInRepo("A", "other"), 0)
		assert.Len(t, m.FindNodesByNameInRepo("A", ""), 1)
	})

	t.Run("find by qual name", func(t *testing.T) {
		assert.NotNil(t, m.GetNodeByQualName("pkg.A"))
		assert.Nil(t, m.GetNodeByQualName("missing"))
	})
}

func TestMemoryStore_GetNodesByIDs(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB()}, nil)
	result := m.GetNodesByIDs([]string{testNodeIDA, "missing", testNodeIDB})
	assert.Len(t, result, 2)
	assert.Contains(t, result, testNodeIDA)
	assert.Contains(t, result, testNodeIDB)
}

func TestMemoryStore_NodesByKind(t *testing.T) {
	m := NewMemoryStore([]*basetypes.Node{testNodeA(), testNodeB(), testNodeC()}, nil)

	count := 0
	for range m.NodesByKind(basetypes.KindFunction) {
		count++
	}
	assert.Equal(t, 2, count)

	count = 0
	for range m.NodesByKind(basetypes.KindType) {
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
	for range m.EdgesByKind(basetypes.EdgeCalls) {
		count++
	}
	assert.Equal(t, 1, count)
}

func TestMemoryStore_AllEdgesAvoidsDuplicates(t *testing.T) {
	m := NewMemoryStore(
		[]*basetypes.Node{testNodeA(), testNodeB()},
		[]*basetypes.Edge{testEdgeAB()},
	)
	assert.Len(t, m.AllEdges(), 1)
}

func TestMemoryStore_ResolveMutex(t *testing.T) {
	m := NewMemoryStore(nil, nil)
	mu1 := m.ResolveMutex()
	mu2 := m.ResolveMutex()
	assert.Same(t, mu1, mu2)
}

func TestMemoryStore_AddBatch(t *testing.T) {
	m := NewMemoryStore(nil, nil)
	m.AddBatch(
		[]*basetypes.Node{testNodeA(), testNodeB()},
		[]*basetypes.Edge{testEdgeAB()},
	)
	assert.Equal(t, 2, m.NodeCount())
	assert.Len(t, m.AllEdges(), 1)

	// AddBatch with nil entries is a no-op.
	beforeNodes := m.NodeCount()
	beforeEdges := len(m.AllEdges())
	m.AddBatch(nil, nil)
	assert.Equal(t, beforeNodes, m.NodeCount())
	assert.Equal(t, beforeEdges, len(m.AllEdges()))
}
