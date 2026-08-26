package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

type csharpAliasMap map[string]string

type csharpUsingInfo struct {
	path         string
	displayName  string
	importedName string
	alias        string
	isExternal   bool
	source       basetypes.ModuleClass
}

func parseCSharpUsing(nodeText string) csharpUsingInfo {
	text := strings.TrimSpace(strings.TrimSuffix(nodeText, ";"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "global"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "using"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "static"))
	if text == "" {
		return csharpUsingInfo{}
	}
	info := csharpUsingInfo{source: basetypes.ModuleUnknown}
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
	if strings.HasPrefix(info.path, "System") || strings.HasPrefix(info.path, "Microsoft") {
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

func resolveCSharpTypeReference(raw string, aliases csharpAliasMap) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return ""
	}
	if aliases != nil {
		if resolved := aliases[name]; resolved != "" {
			return resolved
		}
		if idx := strings.Index(name, "<"); idx >= 0 {
			base := strings.TrimSpace(name[:idx])
			if resolved := aliases[base]; resolved != "" {
				return resolved
			}
		}
	}
	return normalizeCSharpTypeName(name)
}

func buildCSharpImportToNode(info csharpUsingInfo) basetypes.ToNode {
	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: strings.ReplaceAll(info.path, ".", "/"), Name: info.importedName, ImportType: basetypes.ImportTypePackage, IsResolved: true}
	toNode.PkgName = info.path
	toNode.Alias = info.alias
	return toNode
}
