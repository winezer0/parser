package memstore

import (
	"context"

	"github.com/winezer0/parser/basetypes"
)

// ContextStore is the cancellation-aware storage abstraction used by semantic
// and resolver layers. Implementations must check ctx before and during
// potentially large reads.
type ContextStore interface {
	GetNodeContext(context.Context, string) (*basetypes.Node, error)
	GetOutEdgesContext(context.Context, string) ([]*basetypes.Edge, error)
	GetInEdgesContext(context.Context, string) ([]*basetypes.Edge, error)
	GetOutEdgesByNodeIDsContext(context.Context, []string) (map[string][]*basetypes.Edge, error)
	GetInEdgesByNodeIDsContext(context.Context, []string) (map[string][]*basetypes.Edge, error)
	AllNodesContext(context.Context) ([]*basetypes.Node, error)
	AllEdgesContext(context.Context) ([]*basetypes.Edge, error)
	GetFileNodesContext(context.Context, string) ([]*basetypes.Node, error)
	FindNodesByNameContext(context.Context, string) ([]*basetypes.Node, error)
	GetNodeByQualNameContext(context.Context, string) (*basetypes.Node, error)
	GetNodesByIDsContext(context.Context, []string) (map[string]*basetypes.Node, error)
	NodesByKindContext(context.Context, basetypes.NodeKind) ([]*basetypes.Node, error)
	EdgesByKindContext(context.Context, basetypes.EdgeKind) ([]*basetypes.Edge, error)
	NodeCountContext(context.Context) (int, error)

	MutationWriter
	AcquireResolution(context.Context) (release func(), err error)
}

// MutationWriter is the cancellation-aware write surface for memory stores.
// It is separate from ContextStore so read-only consumers do not depend on
// mutation capabilities.
type MutationWriter interface {
	AddNodeContext(context.Context, *basetypes.Node) error
	AddBatchContext(context.Context, []*basetypes.Node, []*basetypes.Edge) error
	AddEdgeContext(context.Context, *basetypes.Edge) error
	RemoveEdgeContext(context.Context, string, string, basetypes.EdgeKind) (bool, error)
	RemoveEdgesByKeyContext(context.Context, []basetypes.EdgeKey) (int, error)
	ApplyEdgeMutationContext(context.Context, basetypes.EdgeMutation) (basetypes.EdgeMutationResult, error)
	SetEdgeProvenanceContext(context.Context, *basetypes.Edge, string) (bool, error)
	PersistEdgeAttributesContext(context.Context, *basetypes.Edge) error
	ReindexEdgeByKeyContext(context.Context, basetypes.EdgeKey, *basetypes.Edge) error
}
