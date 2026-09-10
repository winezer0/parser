// Package importclassification manages temporary import classification metadata.
package importclassification

import "github.com/winezer0/parser/basetypes"

const metaImportModuleClass = "_import_module_class"

// ClearMeta removes parser-only import classification metadata.
func ClearMeta(edge *basetypes.Edge) {
	if edge == nil || edge.Kind != basetypes.EdgeImports || edge.Meta == nil {
		return
	}
	delete(edge.Meta, metaImportModuleClass)
}

// PromoteNode promotes parser-only import metadata into typed fields.
func PromoteNode(node *basetypes.Node) {
	if node == nil || node.Kind != basetypes.KindImport || node.Meta == nil {
		return
	}
	if class, ok := node.Meta[metaImportModuleClass].(basetypes.ModuleClass); ok {
		node.ModuleClass = class
		if basetypes.IsExternalModuleClass(class) {
			node.ResolutionState = basetypes.ResolutionExternal
		} else {
			node.ResolutionState = basetypes.ResolutionUnresolved
		}
	}
	delete(node.Meta, metaImportModuleClass)
}

// ApplyMeta carries typed import classification through node construction.
func ApplyMeta(meta map[string]any, class basetypes.ModuleClass) map[string]any {
	if meta == nil {
		meta = map[string]any{}
	}
	meta[metaImportModuleClass] = class
	return meta
}
