package memstore

import (
	"context"
	"sync"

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
	GetRepoNodesContext(context.Context, string) ([]*basetypes.Node, error)
	FindNodesByNameContext(context.Context, string) ([]*basetypes.Node, error)
	FindNodesByNameInRepoContext(context.Context, string, string) ([]*basetypes.Node, error)
	GetNodeByQualNameContext(context.Context, string) (*basetypes.Node, error)
	GetNodesByIDsContext(context.Context, []string) (map[string]*basetypes.Node, error)
	NodesByKindContext(context.Context, basetypes.NodeKind) ([]*basetypes.Node, error)
	EdgesByKindContext(context.Context, basetypes.EdgeKind) ([]*basetypes.Edge, error)
	NodeCountContext(context.Context) (int, error)

	AddEdge(*basetypes.Edge)
	RemoveEdge(string, string, basetypes.EdgeKind) bool
	ResolveMutex() *sync.Mutex
	SetEdgeProvenance(*basetypes.Edge, string) bool
	PersistEdgeAttributes(*basetypes.Edge)
	AddBatch([]*basetypes.Node, []*basetypes.Edge)
	AddNode(*basetypes.Node)
	ReindexEdge(*basetypes.Edge, string)
}

// MutationWriter is the cancellation-aware write surface for memory stores.
// It is separate from ContextStore so read-only consumers do not depend on
// mutation capabilities.
type MutationWriter interface {
	AddNodeContext(context.Context, *basetypes.Node) error
	AddBatchContext(context.Context, []*basetypes.Node, []*basetypes.Edge) error
	AddEdgeContext(context.Context, *basetypes.Edge) error
	RemoveEdgeContext(context.Context, string, string, basetypes.EdgeKind) (bool, error)
	SetEdgeProvenanceContext(context.Context, *basetypes.Edge, string) (bool, error)
	PersistEdgeAttributesContext(context.Context, *basetypes.Edge) error
	ReindexEdgeContext(context.Context, *basetypes.Edge, string) error
}
