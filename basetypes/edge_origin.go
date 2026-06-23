package basetypes

// 代码里的两套码 关联边 可信度层级体系
// 1. 细粒度层级：Origin（最精细，6 档）
// 就是之前的 OriginXXX 常量，代表具体解析方式：
// lsp_resolved
// lsp_dispatch
// ast_resolved
// ast_inferred
// text_matched
// speculative
// 2. 粗粒度层级：Tier（聚合后 3 大档，用于展示 / 筛选）
// 由 ResolvedBy() 函数合并而来，对应你新增的三个常量：
// lsp：LSP 高精度解析
// ast：AST 结构化解析
// heuristic：启发式 / 推断 / 低精度匹配

// 关联边解析来源常量定义（Origin）
// 代表代码语义关系的解析置信等级，优先级从高到低依次排列
// 统一使用 MeetsMinTier、OriginRank 工具方法完成等级比对与筛选
const (
	// OriginLSPResolved 最高置信等级：LSP/编译器级精准解析
	// 由 LSP、Go 标准类型库、SCIP 等专业工具确认，目标符号完全精准匹配
	// 结果等同于编译器判定，可安全用于代码重构、严谨架构分析
	OriginLSPResolved = "lsp_resolved"

	// OriginLSPDispatch  LSP 接口派发解析
	// 由语义分析工具识别接口到实现类的派发关系，精准度略低于直接符号匹配
	OriginLSPDispatch = "lsp_dispatch"

	// OriginASTResolved  抽象语法树精准解析
	// 基于 Tree-sitter 等工具解析同编译单元内的代码结构，目标唯一无歧义
	// 不依赖完整类型系统，但属于代码原生结构关系，结果可靠
	OriginASTResolved = "ast_resolved"

	// OriginASTInferred  抽象语法树推断解析
	// 基于 AST 提取的类型信息做逻辑推断，未经编译器校验，可信度中等
	OriginASTInferred = "ast_inferred"

	// OriginTextMatched  纯文本名称匹配（低置信）
	// 仅通过标识符名称匹配生成关联，无语法/结构校验，存在误判可能
	OriginTextMatched = "text_matched"

	// OriginSpeculative  推测/动态派发（最低置信）
	// 针对动态调用、反射调用、装饰器、注册表隐式派发等隐藏调用关系做猜测性推断
	// 默认隐藏，仅主动开启查询才会展示；节点会标记 Meta[MetaSpeculative]=true
	OriginSpeculative = "speculative"
)

// 解析等级粗粒度分类常量
// 由细粒度 Origin 解析来源聚合得到，用于界面展示、数据统计、通用筛选
const (
	// TierLSP 编译器/LSP 级精准解析，可信度最高
	TierLSP = "lsp"
	// TierAST 抽象语法树结构化解析，结果无歧义
	TierAST = "ast"
	// TierHeuristic 启发式/推断/文本匹配解析，存在不确定性
	TierHeuristic = "heuristic"
)

// OriginRank 将解析来源字符串转换为对应的数值等级，用于可信度对比、排序与筛选
// 数值越大代表置信度/精准度越高；空值或未知来源统一返回 0，优先级最低
// 未知来源按旧版规则做兼容推断处理
func OriginRank(origin string) int {
	switch origin {
	case OriginLSPResolved:
		// LSP 精准解析（最高置信）
		return 6
	case OriginLSPDispatch:
		// LSP 接口派发解析
		return 5
	case OriginASTResolved:
		// AST 结构精准解析
		return 4
	case OriginASTInferred:
		// AST 逻辑推断解析
		return 3
	case OriginTextMatched:
		// 纯文本名称匹配
		return 2
	case OriginSpeculative:
		// 推测/动态调用（最低有效置信）
		return 1
	}
	// 空值、未知解析来源，返回 0
	return 0
}

// MeetsMinTier 校验解析来源是否满足最低置信等级要求
// 规则：
// 1. 未指定最低等级(minTier 为空)，直接放行，不做过滤
// 2. 存在最低等级要求时，对比两者数值排名，当前来源置信度大于等于阈值则通过
// 3. 来源(origin)为空且存在等级阈值，直接判定不通过
// 如需兼容旧数据，应先通过 DefaultOriginFor 补全来源信息再校验
func MeetsMinTier(origin, minTier string) bool {
	if minTier == "" {
		// 无最低等级限制，全部通过
		return true
	}
	// 转换为数值等级后比较：当前来源等级 >= 最低要求等级 则校验通过
	return OriginRank(origin) >= OriginRank(minTier)
}

// DefaultOriginFor 为未设置解析来源(Origin)的关联边生成默认来源标识
// 适配未升级字段的数据源、历史旧索引数据，结合关联类型、置信度、语义来源元数据综合判定
// 该函数返回结果永远不为空，保证所有边都拥有有效解析等级
func DefaultOriginFor(kind EdgeKind, confidence float64, semanticSource string) string {
	// 优先判断语义来源元数据，存在则按规则分配 LSP 等级
	if semanticSource != "" {
		// 接口实现、方法重写类关系，标记为 LSP 接口派发解析
		if kind == EdgeImplements || kind == EdgeOverrides {
			return OriginLSPDispatch
		}
		// 其余有效语义来源关系，标记为 LSP 精准解析
		return OriginLSPResolved
	}

	// 第一大类：纯结构化语法关系，由解析器直接提取，结果无歧义，统一标记为 AST 精准解析
	switch kind {
	case EdgeDefines, EdgeImports, EdgeContains, EdgeExtends, EdgeMemberOf,
		EdgeImplements, EdgeProvides, EdgeConsumes, EdgeMatches, EdgeBridges,
		// Coverage structural edges  覆盖结构边：
		// 提取器为每条边生成一个明确的源→目标绑定，因此它们共享AST解析后的层级。
		EdgeParamOf, EdgeAliases, EdgeComposes, EdgeOverrides, EdgeLicensedAs,
		EdgeOwns, EdgeAuthored, EdgeGeneratedBy, EdgeDependsOnModule,
		EdgePackageWorkspaceMember,
		EdgeCaptures,
		// Framework-layer edges 框架层关联：
		// 路由、消息队列、ORM、组件渲染等结构化识别关系
		// 每个都由一个提取器实现，该提取器已经证明了相关性
		//（通过合约管道从处理器到路由，通过ORM检测器从模型到表，通过JSX遍历从父节点到子节点），
		// 因此它们在ast_resolved上运行。
		EdgeHandlesRoute, EdgeProducesTopic, EdgeConsumesTopic,
		EdgeModelsTable, EdgeRendersChild,

		// 数据流关系：变量流向、参数、返回值链路
		// 数据流边。EdgeValueFlow 是在程序内部进行的，并且在提取时已完全解析。
		// EdgeArgOf / EdgeReturnsTo 在后置解析通过两端后，会继承 ast_resolved；
		// 此处的调度器仅标记默认层级，以确保新生成的边能够清晰分类。
		EdgeValueFlow, EdgeArgOf, EdgeReturnsTo,

		// 基础设施资源关系：容器、配置、挂载、端口、环境变量等
		// Infrastructure-graph edges. 基础设施图的边。
		// 每条边都由一个提取器（K8s/Kustomize/Dockerfile）实现，
		//该提取器会从配置文本中结构化地解析出关系。
		EdgeConfigures, EdgeMounts, EdgeExposes, EdgeDependsOn, EdgeUsesEnv,
		//  Capability edges 从已有的结构边合成的能力边
		// (reads_config / reads / writes) 处于同一层级。
		EdgeReadsEnv, EdgeAccessesField,
		// 跨仓库类型继承、实现关系（不含跨仓库调用）
		// Cross-repo type-hierarchy edges parallel the structural
		// 跨仓库类型层级关联边与普通实现、继承类结构化关系规则一致，统一使用AST精准解析等级
		// 特意排除跨仓库调用边：该类边属于推导型调用关系，后续将根据置信度规则自动判定等级
		EdgeCrossRepoImplements, EdgeCrossRepoExtends:
		return OriginASTResolved
	}

	// 第二大类：推导类关系，根据置信度分值划分等级
	// 由分辨率推导出的边缘将回退到置信度分数。
	switch {
	case confidence >= 0.9:
		// 高置信度，归类为 AST 精准解析
		return OriginASTResolved
	case confidence >= 0.5:
		// 中等置信度，归类为 AST 推断解析
		return OriginASTInferred
	}
	// 置信度不足，降级为纯文本名称匹配
	return OriginTextMatched
}

// ResolvedBy 将细粒度解析来源 Origin 归类为三大粗粒度解析等级
// 输出结果赋值给 Edge.Tier 字段，供前端界面、数据报表、拓扑筛选使用
// 兼容历史无来源数据，空值/未知来源统一兜底为启发式等级
func ResolvedBy(origin string) string {
	switch origin {
	case OriginLSPResolved, OriginLSPDispatch:
		// LSP 精准解析、接口派发解析 → LSP 等级
		return TierLSP
	case OriginASTResolved:
		// AST 精准结构解析 → AST 等级
		return TierAST
	case OriginASTInferred, OriginTextMatched:
		// AST 推断、纯文本名称匹配 → 启发式等级
		return TierHeuristic
	}
	// 空来源、未知来源、推测型关系，统一兜底为启发式等级
	return TierHeuristic
}

// EdgeTierScore 根据关联边的解析来源 Origin 计算 0~1 置信权重分值
// 若未标记解析来源，则降级依据关联边类型判定分值
// 该方法为数据流、调用链路置信度排序的统一换算入口，保证 flow_between、taint_paths、trace_path
// 等不同查询功能的链路可信度计算规则完全一致
func EdgeTierScore(origin string, kind EdgeKind) float64 {
	// 优先根据细粒度解析来源匹配置信分值
	switch origin {
	case OriginLSPResolved:
		// LSP 精准解析，置信满分 1.0
		return 1
	case OriginLSPDispatch:
		// LSP 接口派发解析
		return 0.95
	case OriginASTResolved:
		// AST 结构化精准解析
		return 0.9
	case OriginASTInferred:
		// AST 逻辑推断解析
		return 0.7
	case OriginTextMatched:
		// 纯文本名称匹配
		return 0.4
	}

	// 无解析来源标记时，按关联边类型兜底计算分值
	// 函数内数据流关系可信度较高；参数/返回值引用属于跨调用链路，初始分值偏低，后续可由解析器提升
	switch kind {
	case EdgeValueFlow:
		// 过程内数据流关系
		return 0.85
	case EdgeArgOf, EdgeReturnsTo:
		// 函数参数、返回值引用关系
		return 0.7
	}
	// 其余未知类型统一默认分值
	return 0.5
}

// 图谱中心性算法（HITS / PageRank）与结果重排序专用的解析来源衰减权重
// 背景说明：LSP 工具会生成大量框架关联、接口派发类边，若全部按满权重计算，
// 会导致框架/工具类代码中心性虚高，掩盖核心业务代码权重。
// 因此对高数量的 LSP 层级、低可信度文本匹配层级做权重衰减，
// 以结构明确的 AST 精准解析作为基准权重，重新平衡代码权重，突出核心业务代码。
// 权重区间被限定在 Min ~ Max 之间，方便上层统一归一化到 [0,1] 区间使用
const (
	// ProvenanceWeightMin 权重最小值：纯文本匹配边，可信度最低，存在误判风险
	ProvenanceWeightMin = 0.5
	// ProvenanceWeightMax 权重最大值：AST精准解析边，作为中心性计算的基准权重（最高可信）
	ProvenanceWeightMax = 1.0
	// provWeightLSP LSP系列解析边权重：此类边数量庞大，主动做权重衰减，避免中心性虚高
	provWeightLSP = 0.6
	// provWeightASTInferred AST推断类边权重：启发式推断结果，小幅降低权重
	provWeightASTInferred = 0.8
)

// ProvenanceWeight 根据关联边的解析来源，计算图谱中心性算法专用权重
// 权重取值区间固定在 [ProvenanceWeightMin, ProvenanceWeightMax]
// 未设置 Origin 的边会调用 DefaultOriginFor 自动补全来源，保证历史索引数据权重规则统一
// 边实例为空时，直接使用最高可信基准权重
func ProvenanceWeight(e *Edge) float64 {
	// 空边实例，返回基准最高权重
	if e == nil {
		return ProvenanceWeightMax
	}

	origin := e.Origin
	// 解析来源为空，结合边类型、置信度、语义来源自动补全默认来源
	if origin == "" {
		sem, _ := e.Meta[MetaSemanticSource].(string)
		origin = DefaultOriginFor(e.Kind, e.Confidence, sem)
	}

	// 按解析来源匹配对应权重
	switch origin {
	case OriginLSPResolved, OriginLSPDispatch:
		// LSP 系列解析边，使用衰减权重
		return provWeightLSP
	case OriginASTResolved:
		// AST 精准结构化解析，使用基准最高权重
		return ProvenanceWeightMax
	case OriginASTInferred:
		// AST 推断解析，使用小幅衰减权重
		return provWeightASTInferred
	case OriginTextMatched:
		// 纯文本名称匹配，使用最低权重
		return ProvenanceWeightMin
	}

	// 未知来源统一兜底为 AST 推断权重
	return provWeightASTInferred
}
