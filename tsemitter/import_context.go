package tsemitter

import "github.com/winezer0/parser/basetypes"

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
