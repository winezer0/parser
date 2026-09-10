package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/importclassification"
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
	line := def.StartLine + 1
	info.path, info.source = em.ApplyImportContext(info.path, info.source)
	meta := importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: info.path}, info.source)
	node := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindImport, Name: info.displayName, FilePath: em.FilePath, StartLine: line, StartCol: def.StartCol, EndLine: line, EndCol: def.EndCol, Language: basetypes.LanguageKotlin, PkgName: em.PkgName, Meta: meta})
	em.Result.AddNode(node)
	toNode1 := basetypes.ToNode{ID: node.ID, IsResolved: true}
	edge1 := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode1, Kind: basetypes.EdgeContains, Line: line})
	em.Result.AddEdge(edge1)
	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: info.path, Name: info.importedName, ImportType: basetypes.ImportTypeModule, Alias: info.alias, IsResolved: true}
	if info.alias == "" {
		toNode = basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: info.path, Name: info.importedName, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageKotlin, IsResolved: false}
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: def.Node, Meta: map[string]any{
		basetypes.MetaImportedName: info.importedName,
		basetypes.MetaImportPath:   kotlinImportModulePath(info.path, info.importedName),
		basetypes.MetaBindingKind:  info.bindingKind,
	}, Classification: basetypes.ImportTargetClassification(info.source), Alias: info.alias})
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
	})
	em.Result.AddEdge(edge)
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
