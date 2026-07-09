package basetypes

import (
	"time"
)

type Node struct {
	ID   string   `json:"id"`
	UID  string   `json:"uid,omitempty"`
	Kind NodeKind `json:"kind"`
	Name string   `json:"name"`
	// ID 与 UID 的区别：
	//
	// ID 是节点在图存储中的主键，格式为 NODE::[kind]::[name]::[file]::[line]::[col]...
	// 包含节点类型（Kind），因此当节点类型重分类时 ID 会变化。
	// ID 是索引器内部使用的定位标识，跨仓库时通过追加 repoPrefix 前缀保证唯一。
	//
	// UID 是基于源码位置的不变哈希：md5(FilePath::StartLine::StartCol::Name)
	// 不包含 Kind，因此节点类型变化时 UID 保持不变。
	// 不包含 RepoPrefix，因此同一源码在不同仓库中产生相同 UID，
	// 可用于跨仓库关联、去重、缓存键和分布式场景。
	// 需要跨仓库精确唯一时，使用 CalcRepoNodeUID() 或外部拼接 repoPrefix + "::" + UID。
	QualName  string   `json:"qual_name,omitempty"`
	FilePath  string   `json:"file_path"`
	StartLine int      `json:"start_line"`
	StartCol  int      `json:"start_col,omitempty"`
	// EndLine 为 0 时省略该字段，文件类型节点无代码行范围
	EndLine  int    `json:"end_line,omitempty"`
	Language string `json:"language"`

	// ArgCount 记录可调用定义节点的形参数量
	ArgCount *int           `json:"arg_count,omitempty"`
	Meta     map[string]any `json:"meta,omitempty"`

	// RepoPrefix 节点所属的依赖包全路径标识。
	// 对应 Go module path、npm package name、Cargo crate 等包管理器的规范路径。
	// 示例：github.com/winezer0/parser、@angular/core、tokio。
	// 它充当代码坐标系的锚点 —— 引擎节点 ID 和 UID 都依赖它保证全局唯一性；
	// 也是跨仓库关联边的端点标识，标记"调用方在 pkgA，被调用方在 pkgB"。
	// 每个节点恒有该值，不做隔离语义使用。
	RepoPrefix string `json:"repo_prefix,omitempty"`

	// WorkspaceID 图谱一级隔离标识，代表组织/团队/产品线边界。
	// 不同 WorkspaceID 的节点之间不允许任何语义匹配
	//（契约、调用、引用均不可穿透）。
	// 必须通过配置显式声明（推荐在 .gortex.yaml 中配置 workspace），
	// 无配置时留空 —— 不隐式降级为 RepoPrefix。
	// 预热阶段按配置统一回填；值为空表示未加入任何 workspace 的节点。
	WorkspaceID string `json:"workspace_id,omitempty"`

	// ProjectID 工作空间内的二级分组标识，代表项目/服务/模块。
	// 仅在所属 WorkspaceID 内有意义，不跨 Workspace 做比较。
	// 单仓库多项目（monorepo）可在 .gortex.yaml 中按子项目划分不同值；
	// 不配置时默认取仓库名称，表示该仓库自成一个项目。
	// 契约匹配限定在同组 (WorkspaceID, ProjectID)，跨 Project 的契约会失效。
	ProjectID string `json:"project_id,omitempty"`

	// AbsoluteFilePath 对应文件在磁盘中的绝对路径。
	// 标准图谱节点中该字段为空，仅由 MCP 层在返回结果副本时填充，
	// 让编辑器、智能体可直接打开文件，无需拼接仓库前缀与文件相对路径。
	AbsoluteFilePath string `json:"absolute_file_path,omitempty"`

	// Origin 用于标记跨服务代理关联功能所生成的代理节点，
	// 代表当前节点仅是其他服务节点的替身。本地索引节点此字段为空；
	// 代理节点格式为 remote:<标识>。该字段仅在创建代理节点时赋值，
	// 只读数据分发不会在此记录来源信息。
	// 此类节点不会参与图谱统计、BM25 检索、集群分析及各类解析运算（可通过 IsProxyNode 判定）。
	Origin string `json:"origin,omitempty"`

	// Stub 标记远程占位节点，该节点的关联关系不会本地加载，
	// 而是通过 /v1/subgraph 接口延迟加载。此字段为 true 时，Origin 必定不为空。
	Stub bool `json:"stub,omitempty"`

	// FetchedAt 记录代理节点及其关联数据最后一次从远端拉取的时间，
	// 用于校验数据是否过期、更新远端同步时间。本地节点该字段值为 0。
	FetchedAt time.Time `json:"fetched_at,omitempty"`
}
