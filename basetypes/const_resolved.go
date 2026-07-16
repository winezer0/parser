package basetypes

import "strings"

const (
	// ResolvedNode 已解析节点统一格式前缀
	ResolvedNode       = "NODE"
	ResolvedNodePrefix = ResolvedNode + "::"
	// UnresolvedNode 未解析统一格式前缀
	UnresolvedNode       = "UNRS"
	UnresolvedNodePrefix = UnresolvedNode + "::"
)

// IsUnresolvedTarget 判断当前ID是否为未解析目标标识
func IsUnresolvedTarget(id string) bool {
	return strings.HasPrefix(id, UnresolvedNodePrefix)
}

// UnresolvedName 提取未解析目标里的原始符号名称
// 通过 ParseUnifiedNodeID 解析统一格式，返回 Name 字段
func UnresolvedName(id string) string {
	if strings.HasPrefix(id, UnresolvedNodePrefix) {
		return ParseUnifiedNodeID(id).Name
	}
	return ""
}


