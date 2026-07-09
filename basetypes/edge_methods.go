package basetypes

// IdentityHash 计算当前关联边的完整唯一标识哈希（128位）
// 哈希计算依据：起点节点、终点节点、关联类型、文件路径、行号、解析来源(Origin)
//
// 该哈希与邻接表去重索引使用的逻辑键做了区分：
// 常规去重键不包含 Origin，当解析来源升级时可直接原地更新原有边，不生成新数据；
// 而本标识哈希将 Origin 作为核心组成部分：仅解析来源不同的两条边，会被判定为不同身份。
// 借此可感知关联边解析来源的隐性变更。
//
// 若需要修改图谱内关联边的 Origin，必须遵循规范流程：废弃旧标识、新建新标识，
// 仅允许通过 Graph.SetEdgeProvenance 方法完成该变更。
func (e *Edge) IdentityHash() EdgeHash {
	return HashEdgeIdentity(EdgeKeyOf(e), e.Origin)
}

// IsSpeculative 判断当前关联边是否为推测型关系
// 此类边默认不会在普通查询结果中展示，仅主动开启筛选后才可见
func (e *Edge) IsSpeculative() bool {
	if e == nil || e.Meta == nil {
		return false
	}
	v, _ := e.Meta[MetaSpeculative].(bool)
	return v
}

// FillToUID 从目标节点填充 ToUID。
// 当边的目标从未解析变为已解析时调用。
func (e *Edge) FillToUID(n *Node) {
	if e.ToUID != "" || n == nil || n.UID == "" {
		return
	}
	e.ToUID = n.UID
}

// MetaReturnUsage 获取调用边预设的返回值使用场景标识
// 非调用边、未标记场景或空实例，统一返回空字符串
func (e *Edge) MetaReturnUsage() string {
	// 边实例或元数据为空，直接返回空
	if e == nil || e.Meta == nil {
		return ""
	}
	// 从元数据中读取返回值使用场景标记
	s, _ := e.Meta[MetaReturnUsage].(string)
	return s
}
