package memstore

import (
	"context"
	"iter"

	"github.com/winezer0/parser/basetypes"
)

func ReadNode(ctx context.Context, store ContextStore, id string) *basetypes.Node {
	node, _ := store.GetNodeContext(ctx, id)
	return node
}

func ReadOutEdges(ctx context.Context, store ContextStore, id string) []*basetypes.Edge {
	edges, _ := store.GetOutEdgesContext(ctx, id)
	return edges
}

func ReadInEdges(ctx context.Context, store ContextStore, id string) []*basetypes.Edge {
	edges, _ := store.GetInEdgesContext(ctx, id)
	return edges
}

func ReadAllNodes(ctx context.Context, store ContextStore) []*basetypes.Node {
	nodes, _ := store.AllNodesContext(ctx)
	return nodes
}

func ReadAllEdges(ctx context.Context, store ContextStore) []*basetypes.Edge {
	edges, _ := store.AllEdgesContext(ctx)
	return edges
}

func ReadFileNodes(ctx context.Context, store ContextStore, path string) []*basetypes.Node {
	nodes, _ := store.GetFileNodesContext(ctx, path)
	return nodes
}

func ReadRepoNodes(ctx context.Context, store ContextStore, repo string) []*basetypes.Node {
	nodes, _ := store.GetRepoNodesContext(ctx, repo)
	return nodes
}

func ReadNodesByName(ctx context.Context, store ContextStore, name string) []*basetypes.Node {
	nodes, _ := store.FindNodesByNameContext(ctx, name)
	return nodes
}

func ReadNodesByNameInRepo(ctx context.Context, store ContextStore, name, repo string) []*basetypes.Node {
	nodes, _ := store.FindNodesByNameInRepoContext(ctx, name, repo)
	return nodes
}

func ReadNodeByQualName(ctx context.Context, store ContextStore, name string) *basetypes.Node {
	node, _ := store.GetNodeByQualNameContext(ctx, name)
	return node
}

func ReadNodesByIDs(ctx context.Context, store ContextStore, ids []string) map[string]*basetypes.Node {
	nodes, _ := store.GetNodesByIDsContext(ctx, ids)
	return nodes
}

func ReadNodesByKind(ctx context.Context, store ContextStore, kind basetypes.NodeKind) iter.Seq[*basetypes.Node] {
	nodes, _ := store.NodesByKindContext(ctx, kind)
	return func(yield func(*basetypes.Node) bool) {
		for _, node := range nodes {
			if !yield(node) {
				return
			}
		}
	}
}

func ReadEdgesByKind(ctx context.Context, store ContextStore, kind basetypes.EdgeKind) iter.Seq[*basetypes.Edge] {
	edges, _ := store.EdgesByKindContext(ctx, kind)
	return func(yield func(*basetypes.Edge) bool) {
		for _, edge := range edges {
			if !yield(edge) {
				return
			}
		}
	}
}
