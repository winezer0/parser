package memstore

import (
	"iter"
	"sync"

	"github.com/winezer0/parser/basetypes"
)

// Store 语义增强层使用的最小存储抽象。
// 方法签名与 graph_store.Store 对齐，graph_memory.Graph 和 graph_sqlite.Store 均天然实现该接口，
// 外部用户亦可传入自定义实现。
type Store interface {
	// GetNode 根据节点 ID 查询单个节点，不存在返回 nil。
	GetNode(id string) *basetypes.Node

	// GetOutEdges 查询指定节点的所有出边。
	GetOutEdges(nodeID string) []*basetypes.Edge

	// GetInEdges 查询指定节点的所有入边。
	GetInEdges(nodeID string) []*basetypes.Edge

	// AllNodes 获取全局所有节点。
	AllNodes() []*basetypes.Node

	// AllEdges 获取全局所有边。
	AllEdges() []*basetypes.Edge

	// GetFileNodes 获取指定文件内的所有节点。
	GetFileNodes(filePath string) []*basetypes.Node

	// AddEdge 新增一条关联边。
	AddEdge(e *basetypes.Edge)

	// RemoveEdge 删除指定来源、目标、类型的边，返回是否删除成功。
	RemoveEdge(from, to string, kind basetypes.EdgeKind) bool

	// ResolveMutex 返回解析专用互斥锁，用于串行执行边修改操作。
	ResolveMutex() *sync.Mutex

	// SetEdgeProvenance 更新单条边的解析来源层级，返回是否发生实际变更。
	SetEdgeProvenance(e *basetypes.Edge, newOrigin string) bool

	// AddBatch 批量新增节点与边关系。
	AddBatch(nodes []*basetypes.Node, edges []*basetypes.Edge)

	// NodeCount 获取全局节点总数。
	NodeCount() int

	// AddNode 新增单个节点。
	AddNode(n *basetypes.Node)

	// ReindexEdge 单条边重索引：目标节点发生变更时同步更新索引。
	ReindexEdge(e *basetypes.Edge, oldTo string)

	// GetRepoNodes 查询指定仓库下的所有节点。
	GetRepoNodes(repoPrefix string) []*basetypes.Node

	// FindNodesByName 根据短名称查找所有同名节点。
	FindNodesByName(name string) []*basetypes.Node

	// FindNodesByNameInRepo 在指定仓库内根据名称查找节点。
	FindNodesByNameInRepo(name, repoPrefix string) []*basetypes.Node

	// GetNodeByQualName 根据完整限定名查询唯一节点。
	GetNodeByQualName(qualName string) *basetypes.Node

	// GetNodesByIDs 批量根据 ID 查询节点，返回映射（ID → 节点）。
	GetNodesByIDs(ids []string) map[string]*basetypes.Node

	// NodesByKind 按节点类型迭代所有匹配的节点。
	NodesByKind(kind basetypes.NodeKind) iter.Seq[*basetypes.Node]

	// EdgesByKind 按边类型迭代所有匹配的边。
	EdgesByKind(kind basetypes.EdgeKind) iter.Seq[*basetypes.Edge]
}
