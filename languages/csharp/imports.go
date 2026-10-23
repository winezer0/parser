package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

type csharpUsingInfo struct {
	global       bool
	path         string
	displayName  string
	importedName string
	alias        string
	isExternal   bool
	source       basetypes.ModuleClass
}

func parseCSharpUsing(nodeText string) csharpUsingInfo {
	text := strings.TrimSpace(strings.TrimSuffix(nodeText, ";"))
	global := strings.HasPrefix(text, "global using ")
	text = strings.TrimSpace(strings.TrimPrefix(text, "global"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "using"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "static"))
	if text == "" {
		return csharpUsingInfo{}
	}
	info := csharpUsingInfo{source: basetypes.ModuleUnknown, global: global}
	if idx := strings.Index(text, "="); idx >= 0 {
		info.alias = strings.TrimSpace(text[:idx])
		info.path = strings.TrimSpace(text[idx+1:])
	} else {
		info.path = text
	}
	if info.path == "" {
		return csharpUsingInfo{}
	}
	info.importedName = csharpImportLeafName(info.path)
	info.displayName = info.importedName
	if info.alias != "" {
		info.displayName = info.alias
	}
	if info.path == "System" || strings.HasPrefix(info.path, "System.") || info.path == "Microsoft" || strings.HasPrefix(info.path, "Microsoft.") {
		info.source = basetypes.ModuleStandardLibrary
	}
	info.isExternal = basetypes.IsExternalModuleClass(info.source)
	return info
}

func csharpImportLeafName(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if idx := strings.LastIndex(path, "."); idx >= 0 {
		return strings.TrimSpace(path[idx+1:])
	}
	return path
}
