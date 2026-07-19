package basetypes

import (
	"sort"
	"strings"
)

var importPathSeparators = []string{"/", ".", "::", "\\"}

// ParserContext 是 parser 的只读外部上下文入口。
//
// 入参说明：
//   - Workspace 描述工作区级别信息。
//   - Module 描述当前文件所属模块的可选提示。
//
// 返回值说明：该结构只作为输入上下文传递，不承担跨文件解析结果输出。
type ParserContext struct {
	Workspace *WorkspaceContext
	Module    *ModuleContext
}

// WorkspaceContext 描述工作区级别的稳定上下文。
//
// 入参说明：
//   - Root 是工作区根目录。
//   - RepoPrefix 是仓库/组织隔离前缀。
//   - WorkspaceID / ProjectID 是上层系统提供的稳定标识。
//
// 返回值说明：字段由调用方构造，parser 仅读取。
type WorkspaceContext struct {
	Root        string
	RepoPrefix  string
	WorkspaceID string
	ProjectID   string
}

// ModuleContext 描述当前文件所属模块的解析提示。
//
// 入参说明：
//   - Root 是模块根目录。
//   - Language 是模块主语言。
//   - ModuleName 是模块名或包名。
//   - Dependencies 记录依赖名到版本或来源的映射。
//   - WorkspacePkgs 记录已知工作区包名。
//   - PathAliases 记录导入别名到真实路径前缀的映射。
//
// 返回值说明：字段由调用方构造，parser 仅读取。
type ModuleContext struct {
	Root          string
	Language      string
	ModuleName    string
	Dependencies  map[string]string
	WorkspacePkgs map[string]bool
	PathAliases   map[string]string
}

// NormalizeImportPath 基于模块别名提示规范化 import 路径。
//
// 入参说明：
//   - importPath 是语言解析器提取出的原始 import 路径。
//
// 返回值说明：命中 PathAliases 时返回替换后的路径，否则返回原路径。
func (c *ParserContext) NormalizeImportPath(importPath string) string {
	if c == nil || c.Module == nil {
		return importPath
	}
	for _, alias := range sortedAliasKeys(c.Module.PathAliases) {
		target := c.Module.PathAliases[alias]
		if importPath == alias {
			return target
		}
		for _, sep := range importPathSeparators {
			prefix := alias + sep
			if strings.HasPrefix(importPath, prefix) {
				targetSep := preferredImportSeparator(target)
				suffix := normalizeImportSuffix(strings.TrimPrefix(importPath, prefix), targetSep)
				return target + targetSep + suffix
			}
		}
	}
	return importPath
}

func sortedAliasKeys(aliases map[string]string) []string {
	keys := make([]string, 0, len(aliases))
	for alias := range aliases {
		keys = append(keys, alias)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) == len(keys[j]) {
			return keys[i] < keys[j]
		}
		return len(keys[i]) > len(keys[j])
	})
	return keys
}

// ClassifyImportSource 基于模块提示分类 import 来源。
//
// 入参说明：
//   - importPath 是已提取的 import 路径。
//
// 返回值说明：只返回 parser 可由上下文确定的 basetypes.Source*；无法判断时返回 SourceImport。
func (c *ParserContext) ClassifyImportSource(importPath string) string {
	if source, ok := c.LookupImportSource(importPath); ok {
		return source
	}
	return SourceImport
}

// LookupImportSource 基于模块提示查找 import 来源。
//
// 入参说明：
//   - importPath 是已提取或已规范化的 import 路径。
//
// 返回值说明：显式命中工作区包或依赖时返回来源和 true，否则返回 false。
func (c *ParserContext) LookupImportSource(importPath string) (string, bool) {
	if c == nil || c.Module == nil {
		return "", false
	}
	for pkg := range c.Module.WorkspacePkgs {
		if matchImportPath(importPath, pkg) {
			return SourceLocal, true
		}
	}
	for dep := range c.Module.Dependencies {
		if matchImportPath(importPath, dep) {
			return SourceDep, true
		}
	}
	return "", false
}

func matchImportPath(importPath, prefix string) bool {
	if importPath == "" || prefix == "" {
		return false
	}
	if importPath == prefix {
		return true
	}
	for _, sep := range importPathSeparators {
		if strings.HasPrefix(importPath, prefix+sep) {
			return true
		}
	}
	canonicalPath := canonicalImportPath(importPath)
	canonicalPrefix := canonicalImportPath(prefix)
	return canonicalPath == canonicalPrefix || strings.HasPrefix(canonicalPath, canonicalPrefix+"/")
}

func preferredImportSeparator(path string) string {
	switch {
	case strings.Contains(path, "\\"):
		return "\\"
	case strings.Contains(path, "::"):
		return "::"
	case strings.Contains(path, "."):
		return "."
	default:
		return "/"
	}
}

func canonicalImportPath(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	path = strings.ReplaceAll(path, "::", "/")
	path = strings.ReplaceAll(path, ".", "/")
	return path
}

func normalizeImportSuffix(suffix, separator string) string {
	for _, sep := range importPathSeparators {
		suffix = strings.ReplaceAll(suffix, sep, separator)
	}
	return suffix
}
