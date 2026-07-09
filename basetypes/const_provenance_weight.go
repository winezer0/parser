package basetypes

// ProvenanceWeight TODO 暂未使用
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
// 未设置 Origin 的边会调用 OriginByEdge 自动补全来源，保证历史索引数据权重规则统一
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
		origin = OriginByEdge(e.Kind, e.Confidence, sem)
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
