package memstore

import (
	"context"

	"github.com/winezer0/parser/basetypes"
)

var _ ContextStore = (*MemoryStore)(nil)

func contextErr(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}

func (m *MemoryStore) GetNodeContext(ctx context.Context, id string) (*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	n := m.getNode(id)
	return n, contextErr(ctx)
}

func (m *MemoryStore) GetOutEdgesContext(ctx context.Context, id string) ([]*basetypes.Edge, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.getOutEdges(id)
	return v, contextErr(ctx)
}

func (m *MemoryStore) GetInEdgesContext(ctx context.Context, id string) ([]*basetypes.Edge, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.getInEdges(id)
	return v, contextErr(ctx)
}

func (m *MemoryStore) GetOutEdgesByNodeIDsContext(ctx context.Context, ids []string) (map[string][]*basetypes.Edge, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	out := make(map[string][]*basetypes.Edge, len(ids))
	for _, id := range ids {
		if err := contextErr(ctx); err != nil {
			return nil, err
		}
		out[id] = m.getOutEdges(id)
	}
	return out, nil
}

func (m *MemoryStore) GetInEdgesByNodeIDsContext(ctx context.Context, ids []string) (map[string][]*basetypes.Edge, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	out := make(map[string][]*basetypes.Edge, len(ids))
	for _, id := range ids {
		if err := contextErr(ctx); err != nil {
			return nil, err
		}
		out[id] = m.getInEdges(id)
	}
	return out, nil
}

func (m *MemoryStore) AllNodesContext(ctx context.Context) ([]*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.allNodes()
	return v, contextErr(ctx)
}

func (m *MemoryStore) AllEdgesContext(ctx context.Context) ([]*basetypes.Edge, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.allEdges()
	return v, contextErr(ctx)
}

func (m *MemoryStore) GetFileNodesContext(ctx context.Context, path string) ([]*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.getFileNodes(path)
	return v, contextErr(ctx)
}

func (m *MemoryStore) GetRepoNodesContext(ctx context.Context, repo string) ([]*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.getRepoNodes(repo)
	return v, contextErr(ctx)
}

func (m *MemoryStore) FindNodesByNameContext(ctx context.Context, name string) ([]*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.findNodesByName(name)
	return v, contextErr(ctx)
}

func (m *MemoryStore) FindNodesByNameInRepoContext(ctx context.Context, name, repo string) ([]*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.findNodesByNameInRepo(name, repo)
	return v, contextErr(ctx)
}

func (m *MemoryStore) GetNodeByQualNameContext(ctx context.Context, name string) (*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.getNodeByQualName(name)
	return v, contextErr(ctx)
}

func (m *MemoryStore) GetNodesByIDsContext(ctx context.Context, ids []string) (map[string]*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	v := m.getNodesByIDs(ids)
	return v, contextErr(ctx)
}

func (m *MemoryStore) NodesByKindContext(ctx context.Context, kind basetypes.NodeKind) ([]*basetypes.Node, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	var out []*basetypes.Node
	for _, v := range m.allNodes() {
		if err := contextErr(ctx); err != nil {
			return nil, err
		}
		if v != nil && v.Kind == kind {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemoryStore) EdgesByKindContext(ctx context.Context, kind basetypes.EdgeKind) ([]*basetypes.Edge, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	var out []*basetypes.Edge
	for _, v := range m.allEdges() {
		if err := contextErr(ctx); err != nil {
			return nil, err
		}
		if v != nil && v.Kind == kind {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemoryStore) NodeCountContext(ctx context.Context) (int, error) {
	if err := contextErr(ctx); err != nil {
		return 0, err
	}
	return m.nodeCount(), nil
}
