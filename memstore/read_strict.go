package memstore

import (
	"context"
	"iter"

	"github.com/winezer0/parser/basetypes"
)

// Strict helpers preserve ContextStore errors for cancellation-sensitive code.
func ReadNodeStrict(ctx context.Context, store ContextStore, id string) (*basetypes.Node, error) {
	return store.GetNodeContext(ctx, id)
}
func ReadOutEdgesStrict(ctx context.Context, store ContextStore, id string) ([]*basetypes.Edge, error) {
	return store.GetOutEdgesContext(ctx, id)
}
func ReadInEdgesStrict(ctx context.Context, store ContextStore, id string) ([]*basetypes.Edge, error) {
	return store.GetInEdgesContext(ctx, id)
}
func ReadAllNodesStrict(ctx context.Context, store ContextStore) ([]*basetypes.Node, error) {
	return store.AllNodesContext(ctx)
}
func ReadAllEdgesStrict(ctx context.Context, store ContextStore) ([]*basetypes.Edge, error) {
	return store.AllEdgesContext(ctx)
}
func ReadFileNodesStrict(ctx context.Context, store ContextStore, path string) ([]*basetypes.Node, error) {
	return store.GetFileNodesContext(ctx, path)
}
func ReadRepoNodesStrict(ctx context.Context, store ContextStore, repo string) ([]*basetypes.Node, error) {
	return store.GetRepoNodesContext(ctx, repo)
}
func ReadNodesByNameStrict(ctx context.Context, store ContextStore, name string) ([]*basetypes.Node, error) {
	return store.FindNodesByNameContext(ctx, name)
}
func ReadNodesByNameInRepoStrict(ctx context.Context, store ContextStore, name, repo string) ([]*basetypes.Node, error) {
	return store.FindNodesByNameInRepoContext(ctx, name, repo)
}
func ReadNodeByQualNameStrict(ctx context.Context, store ContextStore, name string) (*basetypes.Node, error) {
	return store.GetNodeByQualNameContext(ctx, name)
}
func ReadNodesByIDsStrict(ctx context.Context, store ContextStore, ids []string) (map[string]*basetypes.Node, error) {
	return store.GetNodesByIDsContext(ctx, ids)
}
func ReadNodesByKindStrict(ctx context.Context, store ContextStore, kind basetypes.NodeKind) (iter.Seq[*basetypes.Node], error) {
	values, err := store.NodesByKindContext(ctx, kind)
	return sliceNodes(values), err
}
func ReadEdgesByKindStrict(ctx context.Context, store ContextStore, kind basetypes.EdgeKind) (iter.Seq[*basetypes.Edge], error) {
	values, err := store.EdgesByKindContext(ctx, kind)
	return sliceEdges(values), err
}

func sliceNodes(values []*basetypes.Node) iter.Seq[*basetypes.Node] {
	return func(yield func(*basetypes.Node) bool) {
		for _, value := range values {
			if !yield(value) {
				return
			}
		}
	}
}

func sliceEdges(values []*basetypes.Edge) iter.Seq[*basetypes.Edge] {
	return func(yield func(*basetypes.Edge) bool) {
		for _, value := range values {
			if !yield(value) {
				return
			}
		}
	}
}
