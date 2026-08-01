package tsemitter

import "github.com/winezer0/parser/basetypes"

// ApplyImportContext applies parser context to an import path and source.
//
// Parameter notes:
//   - importPath is the import path extracted by the language parser.
//   - source is the basetypes.Source* value inferred by language heuristics.
//
// Return notes: it returns the normalized import path and final Source value.
// Explicit parser context matches take priority over language heuristics.
func (e *NodeEmitter) ApplyImportContext(importPath, source string) (string, string) {
	source = basetypes.NormalizeImportSource(source)
	if e == nil || e.Context == nil {
		return importPath, source
	}
	if ctxSource, ok := e.Context.LookupImportSource(importPath); ok {
		return e.Context.NormalizeImportPath(importPath), ctxSource
	}
	normalized := e.Context.NormalizeImportPath(importPath)
	if ctxSource, ok := e.Context.LookupImportSource(normalized); ok {
		return normalized, ctxSource
	}
	return normalized, source
}
