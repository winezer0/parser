package imports

import (
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// ImportCodeUnitHint derives a normalized logical target hint from one language import fact.
// The returned data type remains owned by basetypes because it is part of the extraction contract.
func ImportCodeUnitHint(language, importPath, importedName, bindingKind string) basetypes.CodeUnitHint {
	logicalPath := normalizeImportUnitPath(language, importPath)
	if strings.EqualFold(language, basetypes.LanguagePHP) && bindingKind == basetypes.ImportBindingKindInclude {
		logicalPath = normalizeImportFilePath(importPath)
	}
	kind := importUnitKind(language)
	if importBindingNamesSymbol(bindingKind) && importedName != "" && importedName != "*" {
		logicalPath = trimImportUnitSymbol(logicalPath, importedName)
	}
	if strings.EqualFold(language, basetypes.LanguageRust) && logicalPath == "crate" {
		kind = basetypes.CodeUnitKindCrate
	}
	return basetypes.CodeUnitHint{
		UnitKind: kind, LogicalPath: logicalPath,
		DisplayName: importUnitDisplayName(logicalPath),
	}
}

func normalizeImportFilePath(value string) string {
	value = strings.ReplaceAll(strings.Trim(strings.TrimSpace(value), "\"'`"), "\\", "/")
	return strings.TrimPrefix(path.Clean(value), "./")
}

// CodeUnitLanguageFamily returns the identity family used by interoperable languages.
func CodeUnitLanguageFamily(language string) string {
	switch strings.ToLower(language) {
	case basetypes.LanguageJava, basetypes.LanguageKotlin:
		return "jvm"
	case basetypes.LanguageJavaScript, basetypes.LanguageTypeScript:
		return "javascript"
	case basetypes.LanguageC, basetypes.LanguageCpp:
		return "c_cpp"
	default:
		return strings.ToLower(language)
	}
}

func importUnitKind(language string) string {
	language = strings.ToLower(language)
	switch language {
	case basetypes.LanguageGo:
		return basetypes.CodeUnitKindPackage
	case basetypes.LanguageJava, basetypes.LanguageKotlin, basetypes.LanguageCSharp, basetypes.LanguagePHP:
		return basetypes.CodeUnitKindNamespace
	case basetypes.LanguageRust:
		return basetypes.CodeUnitKindModule
	case basetypes.LanguageC, basetypes.LanguageCpp:
		return basetypes.CodeUnitKindHeader
	default:
		return basetypes.CodeUnitKindModule
	}
}

func normalizeImportUnitPath(language, value string) string {
	value = strings.Trim(strings.TrimSpace(value), "\"'`")
	switch strings.ToLower(language) {
	case basetypes.LanguageJava, basetypes.LanguageKotlin, basetypes.LanguageCSharp, basetypes.LanguagePHP:
		value = strings.ReplaceAll(value, "\\", "/")
		value = strings.ReplaceAll(value, ".", "/")
	case basetypes.LanguageRust:
		value = strings.ReplaceAll(value, "::", "/")
	case basetypes.LanguagePython:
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
	switch kind {
	case basetypes.ImportBindingKindNamed, basetypes.ImportBindingKindDefault,
		basetypes.ImportBindingKindStaticMember, basetypes.ImportBindingKindReExport:
		return true
	default:
		return false
	}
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
