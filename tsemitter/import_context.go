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
	if e == nil || e.Context == nil {
		return importPath, moduleClass
	}
	if class, ok := e.Context.LookupImportModule(importPath); ok {
		return e.Context.NormalizeImportPath(importPath), class
	}
	normalized := e.Context.NormalizeImportPath(importPath)
	if class, ok := e.Context.LookupImportModule(normalized); ok {
		return normalized, class
	}
	return normalized, moduleClass
}
