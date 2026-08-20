package basetypes

import (
	"sort"
	"strings"
)

var importPathSeparators = []string{"/", ".", "::", "\\"}

// ParserContext is the parser's read-only external context entry point.
//
// Parameter notes:
//   - Workspace describes workspace-level information.
//   - Module describes optional hints for the module that owns the current file.
//
// Return notes: this structure is used only to pass input context and does not
// carry cross-file parse results.
type ParserContext struct {
	Workspace *WorkspaceContext
	Module    *ModuleContext
}

// WorkspaceContext describes stable workspace-level context.
//
// Parameter notes:
//   - Root is the workspace root directory.
//   - RepoPrefix is the repository or organization isolation prefix.
//   - WorkspaceID and ProjectID are stable identifiers provided by an upper-layer system.
//
// Return notes: the caller constructs these fields and the parser only reads them.
type WorkspaceContext struct {
	Root         string
	RepoPrefix   string
	WorkspaceID  string
	RepositoryID string
	ProjectID    string
	ScopeID      string
}

// ModuleContext describes parse hints for the module that owns the current file.
//
// Parameter notes:
//   - Root is the module root directory.
//   - Language is the module's primary language.
//   - ModuleName is the module or package name.
//   - Dependencies records a mapping from dependency name to version or source.
//   - WorkspacePkgs records known workspace package names.
//   - PathAliases records mappings from import aliases to real path prefixes.
//
// Return notes: the caller constructs these fields and the parser only reads them.
type ModuleContext struct {
	Root          string
	Language      string
	ModuleName    string
	Dependencies  map[string]string
	WorkspacePkgs map[string]bool
	PathAliases   map[string]string
	ImportNames   ImportNames
}

// ImportNames stores declared import names for one language context.
type ImportNames struct {
	ByPath map[string]string
}

// ImportName returns the configured declared name for an import path.
func (c *ParserContext) ImportName(importPath string) (string, bool) {
	if c == nil || c.Module == nil {
		return "", false
	}
	name, ok := c.Module.ImportNames.ByPath[importPath]
	return name, ok && name != ""
}

// NormalizeImportPath normalizes an import path using module alias hints.
//
// Parameter notes:
//   - importPath is the raw import path extracted by the language parser.
//
// Return notes: if PathAliases matches, it returns the rewritten path;
// otherwise it returns the original path.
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

// ClassifyImportSource classifies the source of an import using module hints.
//
// Parameter notes:
//   - importPath is the extracted import path.
//
// Return notes: it only returns basetypes.Source* values that can be determined
// from parser context. When it cannot decide, it returns SourceImport.
func (c *ParserContext) ClassifyImportSource(importPath string) string {
	if source, ok := c.LookupImportSource(importPath); ok {
		return source
	}
	return SourceImport
}

// LookupImportSource looks up the source of an import using module hints.
//
// Parameter notes:
//   - importPath is the extracted or normalized import path.
//
// Return notes: it returns the source and true when the path explicitly matches
// a workspace package or dependency; otherwise it returns false.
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
