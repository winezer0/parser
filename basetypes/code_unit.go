package basetypes

import (
	"path"
	"strings"
)

const (
	CodeUnitKindPackage   = "package"
	CodeUnitKindModule    = "module"
	CodeUnitKindNamespace = "namespace"
	CodeUnitKindCrate     = "crate"
	CodeUnitKindHeader    = "header"
)

// IsCodeUnitKind reports whether kind belongs to the canonical code-unit vocabulary.
func IsCodeUnitKind(kind string) bool {
	switch kind {
	case CodeUnitKindPackage, CodeUnitKindModule, CodeUnitKindNamespace, CodeUnitKindCrate, CodeUnitKindHeader:
		return true
	default:
		return false
	}
}

// CodeUnitHint describes a parser-derived logical import target without claiming resolution.
type CodeUnitHint struct {
	UnitKind    string `json:"unit_kind,omitempty"`
	ModuleID    string `json:"module_id,omitempty"`
	LogicalPath string `json:"logical_path,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
}

// CodeUnitIdentity identifies one language-level package, module, namespace, crate, or header unit.
type CodeUnitIdentity struct {
	UnitID      string      `json:"unit_id"`
	UnitKind    string      `json:"unit_kind"`
	Language    string      `json:"language"`
	Ecosystem   string      `json:"ecosystem,omitempty"`
	ModuleID    string      `json:"module_id,omitempty"`
	LogicalPath string      `json:"logical_path,omitempty"`
	DisplayName string      `json:"display_name,omitempty"`
	PhysicalDir string      `json:"physical_dir,omitempty"`
	WorkspaceID string      `json:"workspace_id,omitempty"`
	RepoPrefix  string      `json:"repo_prefix,omitempty"`
	ProjectID   string      `json:"project_id,omitempty"`
	ScopeID     string      `json:"scope_id,omitempty"`
	ModuleClass ModuleClass `json:"module_class,omitempty"`
}

// ImportCodeUnitHint derives a normalized logical target hint from one language import fact.
func ImportCodeUnitHint(language, importPath, importedName, bindingKind string) CodeUnitHint {
	logicalPath := normalizeImportUnitPath(language, importPath)
	kind := importUnitKind(language, bindingKind)
	if importBindingNamesSymbol(bindingKind) && importedName != "" && importedName != "*" {
		logicalPath = trimImportUnitSymbol(logicalPath, importedName)
	}
	if strings.EqualFold(language, LanguageRust) && logicalPath == "crate" {
		kind = CodeUnitKindCrate
	}
	return CodeUnitHint{
		UnitKind: kind, LogicalPath: logicalPath,
		DisplayName: importUnitDisplayName(logicalPath),
	}
}

// CodeUnitLanguageFamily returns the identity family used by interoperable languages.
func CodeUnitLanguageFamily(language string) string {
	switch strings.ToLower(language) {
	case LanguageJava, LanguageKotlin:
		return "jvm"
	case LanguageJavaScript, LanguageTypeScript:
		return "javascript"
	case LanguageC, LanguageCpp:
		return "c_cpp"
	default:
		return strings.ToLower(language)
	}
}

func importUnitKind(language, bindingKind string) string {
	language = strings.ToLower(language)
	switch language {
	case LanguageGo:
		return CodeUnitKindPackage
	case LanguageJava, LanguageKotlin, LanguageCSharp, LanguagePHP:
		if language == LanguagePHP && bindingKind == ImportBindingKindInclude {
			return CodeUnitKindModule
		}
		return CodeUnitKindNamespace
	case LanguageRust:
		return CodeUnitKindModule
	case LanguageC, LanguageCpp:
		return CodeUnitKindHeader
	default:
		return CodeUnitKindModule
	}
}

func normalizeImportUnitPath(language, value string) string {
	value = strings.Trim(strings.TrimSpace(value), "\"'`")
	switch strings.ToLower(language) {
	case LanguageJava, LanguageKotlin, LanguageCSharp, LanguagePHP:
		value = strings.ReplaceAll(value, "\\", "/")
		value = strings.ReplaceAll(value, ".", "/")
	case LanguageRust:
		value = strings.ReplaceAll(value, "::", "/")
	case LanguagePython:
		value = normalizePythonImportPath(value)
	default:
		value = strings.ReplaceAll(value, "\\", "/")
	}
	return strings.TrimPrefix(path.Clean(value), "./")
}

func normalizePythonImportPath(value string) string {
	leadingDots := len(value) - len(strings.TrimLeft(value, "."))
	remainder := strings.ReplaceAll(strings.TrimLeft(value, "."), ".", "/")
	if leadingDots == 0 {
		return remainder
	}
	if leadingDots <= 1 {
		return strings.Repeat(".", leadingDots) + "/" + remainder
	}
	return strings.Repeat("../", leadingDots-1) + remainder
}

func importBindingNamesSymbol(kind string) bool {
	return kind == ImportBindingKindNamed || kind == ImportBindingKindDefault || kind == ImportBindingKindStaticMember || kind == ImportBindingKindReExport
}

func trimImportUnitSymbol(logicalPath, importedName string) string {
	if path.Base(logicalPath) == importedName {
		return path.Dir(logicalPath)
	}
	return logicalPath
}

func importUnitDisplayName(logicalPath string) string {
	if logicalPath == "" || logicalPath == "." {
		return ""
	}
	return path.Base(logicalPath)
}
