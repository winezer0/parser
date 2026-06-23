package rust

import "strings"

type rustAliasMap map[string]string

type rustUseInfo struct {
	path         string
	importedName string
	displayName  string
	alias        string
	isExternal   bool
}

func parseRustUse(text string) rustUseInfo {
	raw := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), "use"), ";"))
	if raw == "" {
		return rustUseInfo{}
	}
	info := rustUseInfo{isExternal: !strings.HasPrefix(raw, "crate::") && !strings.HasPrefix(raw, "super::") && !strings.HasPrefix(raw, "self::")}
	if idx := strings.LastIndex(raw, " as "); idx >= 0 {
		info.alias = strings.TrimSpace(raw[idx+4:])
		raw = strings.TrimSpace(raw[:idx])
	}
	info.path = raw
	info.importedName = normalizeRustTypeName(raw)
	if idx := strings.LastIndex(info.importedName, "::"); idx >= 0 {
		info.importedName = strings.TrimSpace(info.importedName[idx+2:])
	}
	info.displayName = info.importedName
	if info.alias != "" {
		info.displayName = info.alias
	}
	return info
}
