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

// RuntimeEnvironment identifies detected execution-host capabilities.
type RuntimeEnvironment string

const (
	RuntimeBrowser     RuntimeEnvironment = "browser"
	RuntimeNode        RuntimeEnvironment = "node"
	RuntimeBrowserNode RuntimeEnvironment = "browser+node"
)

// SupportsRuntime reports whether available includes the required runtime.
func SupportsRuntime(available, required RuntimeEnvironment) bool {
	if required == "" {
		return false
	}
	return available == required || available == RuntimeBrowserNode
}

// ValidRuntimeEnvironment reports whether a runtime value is supported as parser context.
func ValidRuntimeEnvironment(environment RuntimeEnvironment) bool {
	switch environment {
	case "", RuntimeBrowser, RuntimeNode, RuntimeBrowserNode:
		return true
	default:
		return false
	}
}

// WorkspaceContext describes stable workspace-level context.
//
// Parameter notes:
//   - Root is the workspace root directory.
//   - RepoPrefix is the canonical repository identity within the workspace.
//   - WorkspaceID and ProjectID are stable identifiers provided by an upper-layer system.
//
// Return notes: the caller constructs these fields and the parser only reads them.
type WorkspaceContext struct {
	Root        string
	RepoPrefix  string
	WorkspaceID string
	ProjectID   string
	ScopeID     string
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
	Root       string
	Language   string
	ModuleName string
	// RustCrateName is the Rust crate name for the current Cargo target.
	RustCrateName string
	// RustCrateTargetID is stable within the owning Cargo package.
	RustCrateTargetID string
	// RustCrateTargetState records whether the current file has one target owner.
	RustCrateTargetState RustCrateTargetState
	// RustLibraryCrateName is the importable crate name of this package's library target.
	RustLibraryCrateName string
	// RustLibraryTargetID is the stable identity of this package's library target.
	RustLibraryTargetID string
	// ModuleClass is the proven ownership of declarations produced from this module.
	ModuleClass        ModuleClass
	RuntimeEnvironment RuntimeEnvironment
	SystemEnvironment  SystemEnvironment
	Dependencies       map[string]string
	WorkspacePkgs      map[string]bool
	PathAliases        map[string]string
	ImportNames        ImportNames
}

// ImportNames stores declared import names for one language context.
type ImportNames struct {
	ByPath map[string]string
}

// CloneParserContext returns a deep copy suitable for immutable parser use.
func CloneParserContext(pc *ParserContext) *ParserContext {
	if pc == nil {
		return nil
	}
	clone := &ParserContext{}
	if pc.Workspace != nil {
		workspace := *pc.Workspace
		clone.Workspace = &workspace
	}
	if pc.Module != nil {
		module := *pc.Module
		module.Dependencies = cloneStringMap(pc.Module.Dependencies)
		module.WorkspacePkgs = cloneBoolMap(pc.Module.WorkspacePkgs)
		module.PathAliases = cloneStringMap(pc.Module.PathAliases)
		module.ImportNames.ByPath = cloneStringMap(pc.Module.ImportNames.ByPath)
		clone.Module = &module
	}
	return clone
}

func cloneStringMap(input map[string]string) map[string]string {
	if input == nil {
		return nil
	}
	output := make(map[string]string, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}

func cloneBoolMap(input map[string]bool) map[string]bool {
	if input == nil {
		return nil
	}
	output := make(map[string]bool, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}

// ImportName returns the configured declared name for an import path.
func (c *ParserContext) ImportName(importPath string) (string, bool) {
	if c == nil || c.Module == nil {
		return "", false
	}
	name, ok := c.Module.ImportNames.ByPath[importPath]
	return name, ok && name != ""
}

// ImportModuleID returns the explicitly configured module that owns an import path.
func (c *ParserContext) ImportModuleID(importPath string) string {
	if c == nil || c.Module == nil {
		return ""
	}
	normalized := c.NormalizeImportPath(importPath)
	if strings.EqualFold(c.Module.Language, LanguageRust) {
		if root := rustImportRoot(normalized); root != "" {
			switch root {
			case "crate", "self", "super":
				return strings.TrimSpace(c.Module.RustCrateTargetID)
			case "std", "core", "alloc", "proc_macro":
				return ""
			}
			if root == strings.TrimSpace(c.Module.RustLibraryCrateName) && c.Module.RustLibraryTargetID != "" {
				return strings.TrimSpace(c.Module.RustLibraryTargetID)
			}
		}
	}
	if isRelativeImportPath(importPath) {
		return c.Module.ModuleName
	}
	// Prefer the current module root for one of its workspace packages. A
	// workspace package path is not a module identity; returning it here makes
	// the same package use a different code-unit key from its declarations.
	if moduleName := strings.TrimSpace(c.Module.ModuleName); moduleName != "" &&
		importPathHasPrefix(normalized, moduleName) {
		return moduleName
	}
	best := ""
	for moduleID := range c.Module.Dependencies {
		if importPathHasPrefix(normalized, moduleID) && len(moduleID) > len(best) {
			best = moduleID
		}
	}
	for moduleID := range c.Module.WorkspacePkgs {
		if importPathHasPrefix(normalized, moduleID) && len(moduleID) > len(best) {
			best = moduleID
		}
	}
	if best == "" && strings.EqualFold(c.Module.Language, LanguageRust) && c.Module.RustCrateTargetState == RustCrateTargetResolved {
		return strings.TrimSpace(c.Module.RustCrateTargetID)
	}
	return best
}

func rustImportRoot(importPath string) string {
	root, _, _ := strings.Cut(strings.ReplaceAll(strings.TrimSpace(importPath), "::", "/"), "/")
	return strings.TrimSpace(root)
}

func isRelativeImportPath(value string) bool {
	value = strings.TrimSpace(value)
	return strings.HasPrefix(value, ".")
}

func importPathHasPrefix(importPath, moduleID string) bool {
	left := normalizeImportLookupPath(importPath)
	right := normalizeImportLookupPath(moduleID)
	return right != "" && (left == right || strings.HasPrefix(left, right+"/"))
}

func normalizeImportLookupPath(value string) string {
	value = strings.ReplaceAll(strings.TrimSpace(value), "::", "/")
	value = strings.NewReplacer("\\", "/", ".", "/").Replace(value)
	return strings.Trim(value, "/")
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

// ClassifyImportModule classifies an import target using module hints.
//
// Parameter notes:
//   - importPath is the extracted import path.
//
// Return notes: unknown imports remain ModuleUnknown until resolver bindings
// provide stronger project or dependency evidence.
func (c *ParserContext) ClassifyImportModule(importPath string) ModuleClass {
	if class, ok := c.LookupImportModule(importPath); ok {
		return class
	}
	return ModuleUnknown
}

// LookupImportModule looks up the module class of an import using module hints.
//
// Parameter notes:
//   - importPath is the extracted or normalized import path.
//
// Return notes: it returns the class and true when the path explicitly matches
// a workspace package or dependency; otherwise it returns false.
func (c *ParserContext) LookupImportModule(importPath string) (ModuleClass, bool) {
	if c == nil || c.Module == nil {
		return ModuleUnknown, false
	}
	for pkg := range c.Module.WorkspacePkgs {
		if matchImportPath(importPath, pkg) {
			return ModuleLocalProject, true
		}
	}
	for dep := range c.Module.Dependencies {
		if matchImportPath(importPath, dep) {
			return ModuleDependency, true
		}
	}
	return ModuleUnknown, false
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
