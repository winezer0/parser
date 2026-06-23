package basetypes

// EdgeKey 关联边逻辑唯一键，用于邻接表去重
// 具备完全相同键值的多条关联边会被合并为单条记录
// 行号纳入键范围：同一函数内多次调用同一目标（如 foo(); foo();）属于独立调用关系，需分别保留
// 同时包含起点、终点节点：若仅使用单侧端点做索引，会丢失多调用方、多调用点的完整拓扑，无法正常遍历跨调用链路
type EdgeKey struct {
	From     string   // 关联边起点节点ID
	To       string   // 关联边终点节点ID
	Kind     EdgeKind // 关联边类型
	FilePath string   // 关联所在文件路径
	Line     int      // 关联所在代码行号
}

// KeyOf 从关联边实例提取逻辑唯一键 edgeKey
// 提取字段：起点、终点、关联类型、文件路径、行号，用于图谱去重与索引匹配
func KeyOf(e *Edge) EdgeKey {
	return EdgeKey{From: string(e.From), To: string(e.To), Kind: e.Kind, FilePath: e.SourceFile, Line: e.Line}
}
