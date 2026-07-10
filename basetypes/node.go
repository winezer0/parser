package basetypes

type Node struct {
	// ID 全局唯一主键，编码 NODE::[kind]::[name]::[file]::[line]::[col]...
	// 包含节点类型（Kind），因此当节点类型重分类时 ID 会变化。
	// ID 是索引器内部使用的定位标识，跨仓库时通过追加 pkgName 前缀保证唯一。
	ID        string   `json:"id"`
	Kind      NodeKind `json:"kind"`
	Name      string   `json:"name"`
	QualName  string   `json:"qual_name,omitempty"` // TODO 需要填充全类名
	FilePath  string   `json:"file_path"`
	StartLine int      `json:"start_line"`
	StartCol  int      `json:"start_col,omitempty"`
	EndLine   int      `json:"end_line,omitempty"`
	EndCol    int      `json:"end_col,omitempty"`
	Language  string   `json:"language"`

	// ArgCount 记录可调用定义节点的形参数量。
	// 使用 *int（指针）而非 int 的原因：
	//   形参数量为 0 的节点（如无参函数）与"未知参数量"在语义上是不同的。
	//   指针类型 nil → 未记录参数量，非 nil（含 0）→ 已确认的参数量。
	//   这种区分对调用边参数匹配（EdgeCalls 的 arity 校验）至关重要。
	//   零值语义：ArgCount == nil 表示"未设置"，区别于"参数数量为 0"。
	ArgCount *int           `json:"arg_count,omitempty"`
	Meta     map[string]any `json:"meta,omitempty"`

	// PkgName 节点所属的依赖包全路径标识。
	// 对应 Go module path、npm package name、Cargo crate 等包管理器的规范路径。
	// 它充当代码坐标系的锚点 —— 引擎节点 ID 依赖它保证全局唯一性；
	// 也是跨仓库关联边的端点标识。
	// 每个节点恒有该值，不做隔离语义使用。
	PkgName string `json:"pkg_name,omitempty"` // TODO 需要写到ID显示中 // TODO 需要补充类名 也要补充到ID显示中
	// WorkspaceID 图谱一级隔离标识，代表组织/团队/产品线边界。
	// 不同 WorkspaceID 的节点之间不允许任何语义匹配
	//（契约、调用、引用均不可穿透）。
	// 必须通过配置显式声明（推荐在 .gortex.yaml 中配置 workspace），
	// 无配置时留空 —— 不隐式降级为 PkgName。
	// 预热阶段按配置统一回填；值为空表示未加入任何 workspace 的节点。
	WorkspaceID string `json:"workspace_id,omitempty"`
}
