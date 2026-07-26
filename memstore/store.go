package memstore

import (
	"iter"
	"sync"

	"github.com/winezer0/parser/basetypes"
)

// Store is the minimal storage abstraction used by the semantic enhancement layer.
// Its method signatures are the semantic-facing subset of graph_store.Store. Both
// graph_memory.Graph and graph_sqlite.Store naturally satisfy this interface, and
// external users may also supply custom implementations.
type Store interface {
	// GetNode retrieves a single node by ID; returns nil if not found.
	GetNode(id string) *basetypes.Node

	// GetOutEdges retrieves all outgoing edges of the given node.
	GetOutEdges(nodeID string) []*basetypes.Edge

	// GetInEdges retrieves all incoming edges of the given node.
	GetInEdges(nodeID string) []*basetypes.Edge

	// AllNodes retrieves all nodes in the store.
	AllNodes() []*basetypes.Node

	// AllEdges retrieves all edges in the store.
	AllEdges() []*basetypes.Edge

	// GetFileNodes retrieves all nodes belonging to the given file.
	GetFileNodes(filePath string) []*basetypes.Node

	// AddEdge adds a new edge.
	AddEdge(e *basetypes.Edge)

	// RemoveEdge deletes the edge matching the given source, target, and kind;
	// returns whether the edge was found and removed.
	RemoveEdge(from, to string, kind basetypes.EdgeKind) bool

	// ResolveMutex returns the mutex dedicated to serializing edge mutation operations.
	ResolveMutex() *sync.Mutex

	// SetEdgeProvenance updates the provenance tier of a single edge;
	// returns whether the value actually changed.
	SetEdgeProvenance(e *basetypes.Edge, newOrigin string) bool

	// PersistEdgeAttributes persists mutable attributes for an existing edge.
	PersistEdgeAttributes(e *basetypes.Edge)

	// AddBatch adds multiple nodes and edges in a batch.
	AddBatch(nodes []*basetypes.Node, edges []*basetypes.Edge)

	// NodeCount returns the total number of nodes in the store.
	NodeCount() int

	// AddNode adds a single node.
	AddNode(n *basetypes.Node)

	// ReindexEdge re-indexes a single edge: updates the index when the target node changes.
	ReindexEdge(e *basetypes.Edge, oldTo string)

	// GetRepoNodes retrieves all nodes under the given repository prefix.
	GetRepoNodes(repoPrefix string) []*basetypes.Node

	// FindNodesByName finds all nodes matching the given short name.
	FindNodesByName(name string) []*basetypes.Node

	// FindNodesByNameInRepo finds nodes by name within a given repository.
	FindNodesByNameInRepo(name, repoPrefix string) []*basetypes.Node

	// GetNodeByQualName retrieves the unique node with the given qualified name.
	GetNodeByQualName(qualName string) *basetypes.Node

	// GetNodesByIDs retrieves multiple nodes by their IDs, returning a map (ID → node).
	GetNodesByIDs(ids []string) map[string]*basetypes.Node

	// NodesByKind iterates over all nodes of the given kind.
	NodesByKind(kind basetypes.NodeKind) iter.Seq[*basetypes.Node]

	// EdgesByKind iterates over all edges of the given kind.
	EdgesByKind(kind basetypes.EdgeKind) iter.Seq[*basetypes.Edge]
}
