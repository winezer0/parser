package langutils

import "strings"

// VisibilityByCase 返回 "public"（Go 风格标识符，首字母大写）或 "package"
func VisibilityByCase(name string) string {
	if name == "" {
		return ""
	}
	c := name[0]
	if c >= 'A' && c <= 'Z' {
		return VisibilityPublic
	}
	return VisibilityPackage
}

// VisibilityByUnderscore 返回 "private"（下划线开头）或 "public"
func VisibilityByUnderscore(name string) string {
	if name == "" {
		return ""
	}
	if name[0] == '_' {
		return VisibilityPrivate
	}
	return VisibilityPublic
}

// VisibilityFromModifiers 从修饰符列表中选择最强的已知修饰符
func VisibilityFromModifiers(modifiers []string, defaultVis string) string {
	for _, m := range modifiers {
		switch strings.TrimSpace(m) {
		case "public", "open", "pub":
			return VisibilityPublic
		case "private", "fileprivate":
			return VisibilityPrivate
		case "protected":
			return VisibilityProtected
		case "internal", "pub(crate)":
			return VisibilityInternal
		case "package", "package-private":
			return VisibilityPackage
		}
	}
	return defaultVis
}
