package basetypes

// 旧版置信度分类标签常量（历史兼容使用）
const (
	// ConfLabelExtracted 原生结构化提取，可信度最高
	ConfLabelExtracted = "EXTRACTED"
	// ConfLabelInferred 算法推断生成，可信度中等
	ConfLabelInferred = "INFERRED"
	// ConfLabelAmbiguous 结果存在歧义，可信度较低
	ConfLabelAmbiguous = "AMBIGUOUS"
)

// ConfidenceLabelFor 根据关联边类型与置信分值返回置信度标签（新 parser 移除了原 basetypes.ConfidenceLabelFor）
func ConfidenceLabelFor(kind EdgeKind, confidence float64) string {
	switch kind {
	case EdgeDefines, EdgeImports, EdgeContains, EdgeExtends,
		EdgeMemberOf, EdgeImplements, EdgeProvides, EdgeConsumes,
		EdgeMatches, EdgeBridges, EdgeParamOf, EdgeAliases,
		EdgeComposes, EdgeOverrides, EdgeLicensedAs, EdgeOwns,
		EdgeAuthored, EdgeGeneratedBy, EdgeDependsOnModule,
		EdgePackageWorkspaceMember, EdgeCaptures,
		EdgeHandlesRoute, EdgeProducesTopic, EdgeConsumesTopic,
		EdgeModelsTable, EdgeRendersChild,
		EdgeValueFlow, EdgeArgOf, EdgeReturnsTo,
		EdgeConfigures, EdgeMounts, EdgeExposes,
		EdgeDependsOn, EdgeUsesEnv,
		EdgeReadsEnv, EdgeAccessesField,
		EdgeCrossRepoImplements, EdgeCrossRepoExtends:
		return ConfLabelExtracted
	}
	switch {
	case confidence >= 0.9:
		return ConfLabelExtracted
	case confidence >= 0.5:
		return ConfLabelInferred
	case confidence > 0:
		return ConfLabelAmbiguous
	default:
		return ConfLabelInferred
	}
}
