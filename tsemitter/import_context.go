package tsemitter

import (
	"github.com/winezer0/parser/basetypes"
	langimports "github.com/winezer0/parser/languages/langutils/imports"
)

// ApplyImportContext applies parser context to an import path and module class.
//
// Parameter notes:
//   - importPath is the import path extracted by the language parser.
//   - moduleClass is inferred by language heuristics.
//
// Return notes: it returns the normalized import path and final module class.
// Explicit parser context matches take priority over language heuristics.
func (e *NodeEmitter) ApplyImportContext(importPath string, moduleClass basetypes.ModuleClass) (string, basetypes.ModuleClass) {
	if e == nil || e.context == nil {
		return importPath, moduleClass
	}
	if class, ok := e.context.LookupImportModule(importPath); ok {
		return e.context.NormalizeImportPath(importPath), class
	}
	normalized := e.context.NormalizeImportPath(importPath)
	if class, ok := e.context.LookupImportModule(normalized); ok {
		return normalized, class
	}
	return normalized, moduleClass
}

// ImportCodeUnitHint derives a target unit hint and enriches it with configured module identity.
func (e *NodeEmitter) ImportCodeUnitHint(language, importPath, importedName, bindingKind string) basetypes.CodeUnitHint {
	hint := langimports.ImportCodeUnitHint(language, importPath, importedName, bindingKind)
	if e != nil && e.context != nil {
		hint.ModuleID = e.context.ImportModuleID(importPath)
	}
	return hint
}
