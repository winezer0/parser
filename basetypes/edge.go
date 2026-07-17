package basetypes

// Edge 代码/基础设施语义图谱 通用关联边结构体
// 用于描述代码、资源、服务之间所有依赖、调用、关联、挂载等拓扑关系
type Edge struct {
	// From 关联边起点节点ID（源节点）
	From string `json:"from"`
	// To 关联边终点节点ID（目标节点）或格式字符串
	To string `json:"to"`
	// Kind 关联边类型，枚举 EdgeKind（调用、继承、实现、挂载、跨仓库等）
	Kind EdgeKind `json:"kind"`
	// Source 边来源分类
	Source string `json:"source,omitempty"`
	// SourceFile 关联关系所在文件路径
	SourceFile string `json:"source_file"`
	// Line 关联关系所在代码行号
	Line int `json:"line"`

	// ArgCount 记录调用边对应的实参数量
	ArgCount *int `json:"arg_count,omitempty"`

	// Confidence 置信度分值，取值 0~1，用于内部过滤、阈值判断
	// JSON 序列化忽略该字段，减少大数据量响应体积
	Confidence float64 `json:"-"`
	// ConfidenceLabel 置信度文本标签，对外展示使用
	ConfidenceLabel string `json:"confidence_label,omitempty"`
	// Origin 原始解析来源：ast_resolved / lsp_resolved / ast_inferred 等
	Origin string `json:"origin,omitempty"`
	// Tier 解析等级分类，由 Origin 归纳得出：ast / lsp / heuristic(启发式)
	// 供前端界面、检索筛选、数据对比展示使用，默认空值，由后置流程填充
	Tier string `json:"tier,omitempty"`
	// CrossRepo 标记是否为跨仓库关联边
	CrossRepo bool `json:"cross_repo,omitempty"`
	// Context Context 表示一个用法相对于目标符号所扮演的参考角色
	// 参数类型可选值：parameter_type、return_type、field、value、type、attribute、generic_arg、call
	// 存储边上的值为空；当 RefContextOf 在 find_usages 中对用法进行分类时，会按需填充，以便代理能够根据用法如何使用该符号来过滤引用
	//（如 `find_usages context:"parameter_type"`）。
	// Context 引用上下文类型，描述当前引用对目标符号的使用角色
	// 存储时为空，仅在查询引用关系时动态填充，**不参与去重与唯一标识**
	//此字段不属于边的身份/去重键的一部分。
	Context string `json:"context,omitempty"`

	// ReturnUsage 调用方对函数返回值的使用方式
	// 可选值：discarded、assigned、partially_ignored、returned、goroutine、deferred、argument、condition
	// 基于内部元数据动态解析生成，用于分析返回值是否被实际使用，**不参与去重与唯一标识**
	ReturnUsage string `json:"return_usage,omitempty"`

	// Via 是合成边界的可读人类可理解的来源信息——即生成该边界的合成框架（如 Swift↔ObjC 桥接、观察者通道、React 的 setState 等），源自 Meta[basetypes.MetaVia]。空
	// 用于直接提取的边；由 enrichSubGraphEdges 按需填充
	// 以便遍历工具能够渲染“— 经过 X”后缀。不属于边的身份/去重键的一部分
	Via string `json:"via,omitempty"` // 不再使用 发现经常没有填写，放在Meta中去
	// Alias is the renamed name carried by a per-binding import or a
	// re-export edge — the local name for `import { x as alias }` and the
	// exported name for `export { x as alias } from `. Empty when the binding
	// is not renamed (the local/exported name equals the upstream name) and
	// on every non-import edge. The edge's To still targets the upstream
	// (original) name, so the alias is the only place the renamed identifier
	// is recorded. Not part of the edge identity / dedup key.
	Alias string `json:"alias,omitempty"`

	// Meta 内部私有元数据字典，仅系统内部逻辑读写
	// 存放语义来源、资源提示、临时标记等内部数据，对外JSON应该完全隐藏，开发测试阶段不需要隐藏
	Meta map[string]any `json:"meta,omitempty"`
}
