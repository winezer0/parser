package imports

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
)

// ClassifyImportModule classifies an import path using shared language and workspace evidence.
func ClassifyImportModule(parserContext *basetypes.ParserContext, language, importPath string) basetypes.ModuleClass {
	if stdlib.IsStdLib(language, importPath) {
		return basetypes.ModuleStandardLibrary
	}
	if parserContext != nil {
		if class := parserContext.ClassifyImportModule(importPath); class != basetypes.ModuleUnknown {
			return class
		}
	}
	if strings.EqualFold(language, basetypes.LanguageGo) && isExternalGoImport(importPath) {
		return basetypes.ModuleDependency
	}
	return basetypes.ModuleUnknown
}

// isExternalGoImport reports whether a Go path uses the third-party domain form.
func isExternalGoImport(importPath string) bool {
	first, _, _ := strings.Cut(strings.TrimSpace(importPath), "/")
	return strings.Contains(first, ".")
}
