package basetypes

// ToNode 边的目标节点描述（统一 resolved 和 unresolved）
// 用于记录边的目标节点完整信息，支持已解析和未解析两种状态
type ToNode struct {
	// === 核心标识字段 ===
	// TODO 考虑统一ID 不管什么时候都返回完整ID格式?
	ID         string `json:"id"`          // 节点ID（resolved 时为真实节点ID，unresolved 时为虚拟ID）
	IsResolved bool   `json:"is_resolved"` // 是否已解析

	// === 基础名称字段 ===
	Name     string `json:"name,omitempty"`      // 符号名称
	QualName string `json:"qual_name,omitempty"` // 限定名（pkg.Type.Method）

	// === 文件路径与源码位置 ===
	FilePath  string `json:"file_path,omitempty"`  // 节点定义文件路径。对应 Node.FilePath
	StartLine int    `json:"start_line,omitempty"` // 起始行号。对应 Node.StartLine
	StartCol  int    `json:"start_col,omitempty"`  // 起始列号。对应 Node.StartCol

	// === 参数数量 ===
	ArgCount *int `json:"arg_count,omitempty"` // 调用实参数量或声明形参数量

	// === 包/模块字段 ===
	Package string `json:"package,omitempty"` // 包名/导入路径
	Module  string `json:"module,omitempty"`  // 模块路径（跨仓库）
	// RepoPrefix 目标节点所属的依赖包全路径标识。
	// 对应 Go module path、npm package name、Cargo crate 等包管理器的规范路径。
	// 使用场景与 Node.RepoPrefix 相同，
	// 在 unresolved 节点中用于构造虚拟 ID 和后续按仓库前缀做去重/匹配。
	RepoPrefix string `json:"repo_prefix,omitempty"`

	// === 所有者 ===
	OwnerID string `json:"owner_id,omitempty"` // 所有者符号 ID（local/param 的作用域函数）

	// === 位置下标（参数等用）===
	PosIndex int `json:"pos_index,omitempty"` // 位置下标（param 节点参数位置）

	// === 作用域起始行（local 节点用）===
	ScopeStart int `json:"scope_start,omitempty"` // 作用域起始行（local 节点的 ownerStartLine）

	// === 节点实体分类（与 Node.Kind 同类型）===
	NodeKind NodeKind `json:"node_kind,omitempty"` // 目标符号类型

	// === 类型细分字段（方法/GRPC专用）===
	TypeName string `json:"type_name,omitempty"` // 所属类型名（方法/字段）

	// === 导入关系专属字段 ===
	ImportType string `json:"import_type,omitempty"` // 导入类型：package/file/class/module/function/constant/variable
	ImportPath string `json:"import_path,omitempty"` // 导入路径（文件路径或命名空间路径）
	Alias      string `json:"alias,omitempty"`       // 绑定级别的本地别名；仅作补充展示，不参与编码与去重
	IsWildcard bool   `json:"is_wildcard,omitempty"` // 是否通配符接收器

	// === GRPC场景专属字段 ===
	Service string `json:"service,omitempty"` // GRPC服务名
	Method  string `json:"method,omitempty"`  // GRPC方法名 / 普通方法名

	// === 语言标识字段（跨语言调用）===
	Language string `json:"language,omitempty"` // 目标语言（如 go, python, java）

	// === 节点前缀类型（标识节点来源）===
	PrefixType string `json:"prefix_type,omitempty"` // 节点前缀类型：ext/std/sys/dep/local

	// === 扩展元数据 ===
	Meta map[string]any `json:"meta,omitempty"`
}
