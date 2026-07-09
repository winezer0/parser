package basetypes

import "strings"

const (
	// ResolvedNodePrefix 已解析节点统一格式前缀
	ResolvedNodePrefix = "NODE::"
	// UnifiedUnresolvedMarker 未解析统一格式前缀
	UnifiedUnresolvedMarker = "UNRS::"
)

// IsUnresolvedTarget 判断当前ID是否为未解析目标标识
func IsUnresolvedTarget(id string) bool {
	return strings.HasPrefix(id, UnifiedUnresolvedMarker)
}

// UnresolvedName 提取未解析目标里的原始符号名称
// 支持两种格式：
//   - 完整格式：UNRS::[kind]::[name]::[file]::[line]::[col]（通过 ParseUnifiedNodeID）
//   - 裸格式：UNRS::Name（直接剥离前缀）
func UnresolvedName(id string) string {
	if strings.HasPrefix(id, UnifiedUnresolvedMarker) {
		toNode := ParseUnifiedNodeID(id)
		if toNode.Name != "" {
			return toNode.Name
		}
		// 兜底：裸格式 UNRS::Name，直接剥离前缀 TODO 移除旧版本格式支持
		return strings.TrimPrefix(id, UnifiedUnresolvedMarker)
	}
	return ""
}
