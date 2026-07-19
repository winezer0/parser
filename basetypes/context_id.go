package basetypes

// ToNodeIDWithContext 使用 ParserContext 补充 ToNode 后生成 ID。
// 参数 to 为待编码目标，pc 为只读解析上下文；返回 context-aware 节点 ID。
func ToNodeIDWithContext(to ToNode, pc *ParserContext) string {
	ApplyParserContextToToNode(&to, pc)
	return to.ToNodeID()
}
