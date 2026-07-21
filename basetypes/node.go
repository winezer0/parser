package basetypes

type Node struct {
	// ID 全局唯一主键，编码 NODE::[kind]::[name]::[file]::[line]::[col]...
	// 包含节点类型（Kind），因此当节点类型重分类时 ID 会变化。
	// ID 是索引器内部使用的定位标识，跨仓库时通过追加 pkgName 前缀保证唯一。
	ID        string   `json:"id"`
	Kind      NodeKind `json:"kind"`
	Name      string   `json:"name"`
	QualName  string   `json:"qual_name,omitempty"` // 全限定名，格式 dir/pkg.Type.Name 或 dir/pkg.Name
	FilePath  string   `json:"file_path"`
	StartLine int      `json:"start_line"`
	StartCol  int      `json:"start_col,omitempty"`
	EndLine   int      `json:"end_line,omitempty"`
	EndCol    int      `json:"end_col,omitempty"`
	Language  string   `json:"language"`
	Ecosys    string   `json:"ecosys,omitempty"` // 框架/生态标识（如 express, nestjs, gin, pubsub）
	// Source 节点来源分类，external 判断必须通过 IsExternalSource 使用该字段。
	Source string `json:"source,omitempty"`

	// ArgCount 记录可调用定义节点的形参数量。
	// 使用 *int（指针）而非 int 的原因：
	//   形参数量为 0 的节点（如无参函数）与"未知参数量"在语义上是不同的。
	//   指针类型 nil → 未记录参数量，非 nil（含 0）→ 已确认的参数量。
	//   这种区分对调用边参数匹配（EdgeCalls 的 arity 校验）至关重要。
	//   零值语义：ArgCount == nil 表示"未设置"，区别于"参数数量为 0"。
	ArgCount *int           `json:"arg_count,omitempty"`
	Meta     map[string]any `json:"meta,omitempty"`

	// PkgName 节点所属的代码级包名。
	// 对于 Go: package 声明名
	// 对于 Java: package 声明路径
	// 对于 TypeScript: package.json name + 模块路径
	// 由语言提取器在解析时自动填充到 NodeEmitter，无需手动设置。
	PkgName string `json:"pkg_name,omitempty"`

	// TypeName 所属类型名。仅对成员类型节点有效：
	//   KindMethod     → 所属类/接口/trait
	//   KindField      → 所属结构体/类
	//   KindEnumMember → 所属枚举
	// 顶层函数/类型/变量等该字段为空。
	// 由语言提取器在创建方法/字段节点时设置。
	TypeName string `json:"type_name,omitempty"`

	// RepoPrefix 节点所属的仓库/组织前缀（多仓库隔离标识）。
	// 由 indexer 的 applyPkgName 设置为 idx.pkgName（如 "repoA" 或 "github.com/org/repo"），
	// 测试中由 prefixNodesEdges 设置。单仓库模式下留空。
	// 用于多仓库场景下隔离不同仓库的节点 FilePath/ID 可能重复的问题。
	RepoPrefix string `json:"repo_prefix,omitempty"`

	// WorkspaceID 图谱一级隔离标识，代表组织/团队/产品线边界。
	// 不同 WorkspaceID 的节点之间不允许任何语义匹配
	//（契约、调用、引用均不可穿透）。
	// 默认自动取仓库目录名（indexer 的 IndexCtx 阶段回填），
	// 也可通过配置显式覆盖；值为空表示未加入任何 workspace 的节点。
	WorkspaceID string `json:"workspace_id,omitempty"`

	// ProjectID 图谱二级隔离标识，代表工作空间内的逻辑项目/模块边界。
	// 工作空间内的契约配对只在同 ProjectID 内进行，跨项目默认不配对。
	// 默认自动从文件路径向上查找项目配置文件推导
	//（go.mod / package.json / Cargo.toml / pyproject.toml / composer.json ...），
	// 也可通过配置显式覆盖。
	ProjectID string `json:"project_id,omitempty"`
}
