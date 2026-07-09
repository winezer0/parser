package basetypes

import (
	"strings"
)

// UnifiedUnresolvedMarker 未解析统一格式前缀
const UnifiedUnresolvedMarker = "UNRS::"

// ResolvedNodePrefix 已解析节点统一格式前缀
const ResolvedNodePrefix = "NODE::"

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
		tn := ParseUnifiedNodeID(id)
		if tn.Name != "" {
			return tn.Name
		}
		// 兜底：裸格式 UNRS::Name，直接剥离前缀
		return strings.TrimPrefix(id, UnifiedUnresolvedMarker)
	}
	return ""
}

// UnresolvedRepoPrefix 从未解析目标ID中提取对应的仓库前缀
func UnresolvedRepoPrefix(id string) string {
	if strings.HasPrefix(id, UnifiedUnresolvedMarker) {
		tn := ParseUnifiedNodeID(id)
		return tn.RepoPrefix
	}
	return ""
}

// BuildUnresolvedID 构造未解析节点 ID（UNRS 统一格式，通过 EncodeToNode 生成）
// 参数：
//
//	name       - 符号名称（必填）
//	qualName   - 限定名，如 "pkg.Type.Method"（可选，传空字符串忽略）
//	filePath   - 文件路径（可选，传空字符串忽略）
//	repoPrefix - 仓库前缀（可选，传空字符串忽略）
func BuildUnresolvedID(name, qualName, filePath, repoPrefix string) string {
	if name == "" {
		return ""
	}
	tn := ToNode{
		IsResolved: false,
		Name:       name,
		QualName:   qualName,
		FilePath:   filePath,
		RepoPrefix: repoPrefix,
	}
	return tn.EncodeToNode()
}
