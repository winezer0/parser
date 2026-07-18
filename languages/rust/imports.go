package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

type rustAliasMap map[string]string

type rustUseInfo struct {
	path         string
	importedName string
	displayName  string
	alias        string
	isExternal   bool
	source       string
}

func parseRustUse(text string) rustUseInfo {
	raw := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), "use"), ";"))
	if raw == "" {
		return rustUseInfo{}
	}
	info := rustUseInfo{source: rustImportSource(raw)}
	info.isExternal = basetypes.IsExternalSource(info.source)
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

func rustImportSource(path string) string {
	if strings.HasPrefix(path, "crate::") || strings.HasPrefix(path, "super::") || strings.HasPrefix(path, "self::") {
		return basetypes.SourceLocal
	}
	if path == "std" || strings.HasPrefix(path, "std::") || path == "core" || strings.HasPrefix(path, "core::") || path == "alloc" || strings.HasPrefix(path, "alloc::") {
		return basetypes.SourceStd
	}
	return basetypes.SourceImport
}
