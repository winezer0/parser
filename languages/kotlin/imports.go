package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

type kotlinAliasMap map[string]string

type kotlinImportInfo struct {
	path         string
	importedName string
	displayName  string
	alias        string
	bindingKind  string
	isExternal   bool
	source       basetypes.ModuleClass
}

// emitImport emits import nodes and import edges.
func (h *KtHandler) emitImport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, aliases kotlinAliasMap) {
	def := m.Captures["import.def"]
	if def == nil || def.Node == nil {
		return
	}
	info := parseKotlinImport(def.Node.Content(src))
	if info.path == "" {
		return
	}
	if info.alias != "" {
		aliases[info.alias] = info.importedName
	}
	line := basetypes.SourceLineFromZeroBased(def.StartLine)
	info.path, info.source = em.ApplyImportContext(info.path, info.source)
	localName := info.alias
	if localName == "" {
		localName = info.importedName
	}
	importPath := kotlinImportModulePath(info.path, info.importedName)
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: info.path, ImportPath: importPath,
		LocalName: localName, ImportedName: info.importedName,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageKotlin, importPath, info.importedName, info.bindingKind),
		StartLine: line, StartCol: def.StartCol,
		BindingKind:      info.bindingKind,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin:           basetypes.OriginASTResolved,
		ModuleClass:      info.source,
	})
}

// kotlinImportModulePath returns the module path after removing imported symbols.
func kotlinImportModulePath(path, importedName string) string {
	suffix := "." + importedName
	if importedName != "" && strings.HasSuffix(path, suffix) {
		return strings.TrimSuffix(path, suffix)
	}
	return path
}

func parseKotlinImport(text string) kotlinImportInfo {
	raw := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "import"))
	if raw == "" {
		return kotlinImportInfo{}
	}
	info := kotlinImportInfo{source: kotlinImportSource(raw)}
	info.isExternal = basetypes.IsExternalModuleClass(info.source)
	if idx := strings.LastIndex(raw, " as "); idx >= 0 {
		info.alias = strings.TrimSpace(raw[idx+4:])
		raw = strings.TrimSpace(raw[:idx])
	}
	info.path = raw
	info.importedName = normalizeKotlinTypeName(raw)
	if info.importedName == "" {
		info.importedName = raw
	}
	info.displayName = info.importedName
	if info.alias != "" {
		info.displayName = info.alias
	}
	info.bindingKind = basetypes.ImportBindingKindNamed
	if info.importedName == "*" {
		info.bindingKind = basetypes.ImportBindingKindWildcard
	}
	return info
}

func kotlinImportSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, ".") {
		return basetypes.ModuleLocalProject
	}
	if strings.HasPrefix(path, "kotlin.") || strings.HasPrefix(path, "java.") || strings.HasPrefix(path, "javax.") {
		return basetypes.ModuleStandardLibrary
	}
	return basetypes.ModuleUnknown
}
