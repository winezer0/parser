package basetypes

// CrossRepoKindFor 根据基础关联边类型，查询对应的跨仓库专用关联边类型
// 仅函数调用、接口实现、类型继承这三类基础关系存在跨仓库变体，其余类型均无对应跨仓库边
// 该映射为全局唯一标准，同时供解析器跨仓库检测逻辑、跨仓库架构分析功能统一使用
// 参数：base - 原始基础关联边类型
// 返回值：
//
//	EdgeKind - 匹配到的跨仓库关联边类型
//	bool - 是否存在对应跨仓库变体（true=存在，false=不存在）
func CrossRepoKindFor(base EdgeKind) (EdgeKind, bool) {
	switch base {
	case EdgeCalls:
		// 函数调用 → 跨仓库调用
		return EdgeCrossRepoCalls, true
	case EdgeImplements:
		// 接口实现 → 跨仓库实现
		return EdgeCrossRepoImplements, true
	case EdgeExtends:
		// 类型继承/扩展 → 跨仓库继承
		return EdgeCrossRepoExtends, true
	}
	// 其余关联边无对应跨仓库类型，返回空值 + 不存在标识
	return "", false
}

// BaseKindForCrossRepo 是 CrossRepoKindFor 的反向映射函数
// 将跨仓库关联边类型还原为对应的原始基础关联边类型
// 入参为非跨仓库类型时，返回 false 表示匹配失败
func BaseKindForCrossRepo(kind EdgeKind) (EdgeKind, bool) {
	switch kind {
	case EdgeCrossRepoCalls:
		return EdgeCalls, true
	case EdgeCrossRepoImplements:
		return EdgeImplements, true
	case EdgeCrossRepoExtends:
		return EdgeExtends, true
	}
	return "", false
}

// BaseKindsForCrossRepo 返回所有拥有对应跨仓库变体的基础关联边类型集合
// 作为全局唯一标准列表，供跨仓库关系检测、候选数据存储等模块直接使用
// 无需遍历匹配函数即可快速获取目标类型清单，提升执行效率
func BaseKindsForCrossRepo() []EdgeKind {
	return []EdgeKind{EdgeCalls, EdgeImplements, EdgeExtends}
}
