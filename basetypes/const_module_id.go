package basetypes

import "strings"

// 标准库模块路径及分类常量
const (
	// ModulePathStdlib Go 标准库模块统一路径标识
	ModulePathStdlib = "stdlib"
	// ModuleKindStdlib 标准库模块类型标签(Meta["module_kind"])
	ModuleKindStdlib = "stdlib"
	// ModuleKindMain 主模块类型标签
	ModuleKindMain = "main"
	// ModuleKindModuleCache 外部缓存模块类型标签
	ModuleKindModuleCache = "module_cache"
	// ModuleKindUnknown 未知模块类型标签
	ModuleKindUnknown = "unknown"
)

// MakeEcoModuleNodeID 生成模块节点的标准唯一标识，使用 ToNode 统一编码格式
// 标识中会包含版本信息，例如不同仓库分别依赖 lodash@3 与 lodash@4 时，
// 会生成两个独立节点，便于后续开展版本差异相关查询分析。
func MakeEcoModuleNodeID(ecosystem, path, version string) string {
	tn := ToNode{
		NodeKind:   KindModule,
		Name:       ShortModuleName(path),
		PkgName:    path,
		Language:   ecosystem,
		Version:    version,
		Source:     SourceExt,
		IsResolved: true,
	}
	return tn.ToNodeID()
}

// ShortModuleName 提取模块路径中最后一段有效名称，用于节点 Name 字段
// 自动剔除路径末尾的主版本后缀 vN，例如 github.com/foo/bar/v2 最终返回 bar
func ShortModuleName(path string) string {
	if path == "" {
		return ""
	}
	parts := strings.Split(path, "/")
	last := parts[len(parts)-1]
	if IsMajorVersionSegment(last) && len(parts) >= 2 {
		return parts[len(parts)-2]
	}
	return last
}

// IsMajorVersionSegment 判断字符串是否为 Go 模块标准主版本后缀（v+数字格式）
// 规则：首字符必须为 v，后续所有字符均为数字，如 v1、v2、v10 等合法格式
func IsMajorVersionSegment(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
