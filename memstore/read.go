package memstore

import (
	"context"
	"iter"

	"github.com/winezer0/parser/basetypes"
)

func MustReadNode(ctx context.Context, store ContextStore, id string) *basetypes.Node {
	return mustRead(store.GetNodeContext(ctx, id))
}

func MustReadOutEdges(ctx context.Context, store ContextStore, id string) []*basetypes.Edge {
	return mustRead(store.GetOutEdgesContext(ctx, id))
}

func MustReadInEdges(ctx context.Context, store ContextStore, id string) []*basetypes.Edge {
	return mustRead(store.GetInEdgesContext(ctx, id))
}

func MustReadAllNodes(ctx context.Context, store ContextStore) []*basetypes.Node {
	return mustRead(store.AllNodesContext(ctx))
}

func MustReadAllEdges(ctx context.Context, store ContextStore) []*basetypes.Edge {
	return mustRead(store.AllEdgesContext(ctx))
}

func MustReadFileNodes(ctx context.Context, store ContextStore, path string) []*basetypes.Node {
	return mustRead(store.GetFileNodesContext(ctx, path))
}

func MustReadRepoNodes(ctx context.Context, store ContextStore, repo string) []*basetypes.Node {
	return mustRead(store.GetRepoNodesContext(ctx, repo))
}

func MustReadNodesByName(ctx context.Context, store ContextStore, name string) []*basetypes.Node {
	return mustRead(store.FindNodesByNameContext(ctx, name))
}

func MustReadNodesByNameInRepo(ctx context.Context, store ContextStore, name, repo string) []*basetypes.Node {
	return mustRead(store.FindNodesByNameInRepoContext(ctx, name, repo))
}

func MustReadNodeByQualName(ctx context.Context, store ContextStore, name string) *basetypes.Node {
	return mustRead(store.GetNodeByQualNameContext(ctx, name))
}

func MustReadNodesByIDs(ctx context.Context, store ContextStore, ids []string) map[string]*basetypes.Node {
	return mustRead(store.GetNodesByIDsContext(ctx, ids))
}

func MustReadNodesByKind(ctx context.Context, store ContextStore, kind basetypes.NodeKind) iter.Seq[*basetypes.Node] {
	nodes := mustRead(store.NodesByKindContext(ctx, kind))
	return func(yield func(*basetypes.Node) bool) {
		for _, node := range nodes {
			if !yield(node) {
				return
			}
		}
	}
}

func MustReadEdgesByKind(ctx context.Context, store ContextStore, kind basetypes.EdgeKind) iter.Seq[*basetypes.Edge] {
	edges := mustRead(store.EdgesByKindContext(ctx, kind))
	return func(yield func(*basetypes.Edge) bool) {
		for _, edge := range edges {
			if !yield(edge) {
				return
			}
		}
	}
}

func mustRead[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
