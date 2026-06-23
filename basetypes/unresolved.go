package basetypes

import (
	"strings"
)

// UnifiedUnresolvedMarker 未解析统一格式前缀
const UnifiedUnresolvedMarker = "UNRS::"

// IsUnresolvedTarget 判断当前ID是否为未解析目标标识
func IsUnresolvedTarget(id string) bool {
	return strings.HasPrefix(id, UnifiedUnresolvedMarker)
}

// UnresolvedName 提取未解析目标里的原始符号名称
func UnresolvedName(id string) string {
	if strings.HasPrefix(id, UnifiedUnresolvedMarker) {
		tn := ParseUnifiedNodeID(NodeString(id))
		return tn.Name
	}
	return ""
}

// UnresolvedRepoPrefix 从未解析目标ID中提取对应的仓库前缀
func UnresolvedRepoPrefix(id string) string {
	if strings.HasPrefix(id, UnifiedUnresolvedMarker) {
		tn := ParseUnifiedNodeID(NodeString(id))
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
	return string(tn.EncodeToNode())
}
