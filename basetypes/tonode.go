package basetypes

// ToNode 边的目标节点描述（统一 resolved 和 unresolved）
// 用于记录边的目标节点完整信息，支持已解析和未解析两种状态
type ToNode struct {
	// === 核心标识字段 ===
	ID         string `json:"id"`          // 节点ID（resolved 时为真实节点ID，unresolved 时为虚拟ID）
	IsResolved bool   `json:"is_resolved"` // 是否已解析

	// === 基础名称字段 ===
	Name     string `json:"name,omitempty"`      // 符号名称
	QualName string `json:"qual_name,omitempty"` // 限定名（pkg.Type.Method）

	// === 文件路径与源码位置 ===
	FilePath  string `json:"file_path,omitempty"`  // 节点定义文件路径。对应 Node.FilePath
	StartLine int    `json:"start_line,omitempty"` // 起始行号。对应 Node.StartLine
	StartCol  int    `json:"start_col,omitempty"`  // 起始列号。对应 Node.StartCol

	// === 类/方法/字段 通用字段 ===
	TypeName string `json:"typename,omitempty"` // 所属类型名（类/方法/字段/GRPC服务名）
	Method   string `json:"method,omitempty"`   // 方法名（普通方法 / GRPC方法）

	// === 导入关系 ===
	ImportType string `json:"import_type,omitempty"` // 导入类型：package/file/class/module/function/constant/variable
	Package    string `json:"package,omitempty"`     // 导入包名或完整导入路径
	Alias      string `json:"alias,omitempty"`       // 绑定级别的本地别名

	// === 节点来源分类 ===
	Origin string `json:"origin,omitempty"` // 符号来源：local/std/ext/sys/rpc

	// === 参数数量 ===
	ArgCount *int `json:"arg_count,omitempty"` // 调用实参数量或声明形参数量

	// RepoPrefix 目标节点所属的依赖包全路径标识。
	RepoPrefix string `json:"repo_prefix,omitempty"`

	// === 所有者 ===
	OwnerID string `json:"owner_id,omitempty"` // 所有者符号 ID（local/param 的作用域函数）

	// === 位置下标（参数等用）===
	PosIndex int `json:"pos_index,omitempty"` // 位置下标（param 节点参数位置）

	// === 作用域起始行（local 节点用）===
	ScopeStart int `json:"scope_start,omitempty"` // 作用域起始行（local 节点的 ownerStartLine）

	// === 节点实体分类（与 Node.Kind 同类型）===
	NodeKind NodeKind `json:"node_kind,omitempty"` // 目标符号类型

	// === 语言标识字段（跨语言调用）===
	Language string `json:"language,omitempty"` // 目标语言（如 go, python, java）

	// === 版本号字段（模块/包版本）===
	Version string `json:"version,omitempty"` // 模块或包的版本号，如 v1.0.0、4.17.0
}
