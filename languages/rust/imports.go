package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

type rustAliasMap map[string]string

type rustUseInfo struct {
	path         string
	importedName string
	displayName  string
	alias        string
	isExternal   bool
	source       string
}

func parseRustUse(text string) rustUseInfo {
	raw := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), "use"), ";"))
	if raw == "" {
		return rustUseInfo{}
	}
	info := rustUseInfo{source: rustImportSource(raw)}
	info.isExternal = basetypes.IsExternalSource(info.source)
	if idx := strings.LastIndex(raw, " as "); idx >= 0 {
		info.alias = strings.TrimSpace(raw[idx+4:])
		raw = strings.TrimSpace(raw[:idx])
	}
	info.path = raw
	info.importedName = normalizeRustTypeName(raw)
	if idx := strings.LastIndex(info.importedName, "::"); idx >= 0 {
		info.importedName = strings.TrimSpace(info.importedName[idx+2:])
	}
	info.displayName = info.importedName
	if info.alias != "" {
		info.displayName = info.alias
	}
	return info
}

func rustImportSource(path string) string {
	if strings.HasPrefix(path, "crate::") || strings.HasPrefix(path, "super::") || strings.HasPrefix(path, "self::") {
		return basetypes.SourceLocal
	}
	if path == "std" || strings.HasPrefix(path, "std::") || path == "core" || strings.HasPrefix(path, "core::") || path == "alloc" || strings.HasPrefix(path, "alloc::") {
		return basetypes.SourceStd
	}
	return basetypes.SourceImport
}

func (h *RustHandler) emitUse(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, aliases rustAliasMap) {
	def := m.Captures["use.def"]
	if def == nil || def.Node == nil {
		return
	}
	info := parseRustUse(def.Node.Content(src))
	if info.path == "" {
		return
	}
	info.path, info.source = em.ApplyImportContext(info.path, info.source)
	if info.alias != "" {
		aliases[info.alias] = normalizeRustTypeName(info.path)
	}
	line := def.StartLine + 1
	meta := basetypes.ApplyImportSourceMeta(map[string]any{basetypes.MetaPath: info.path}, info.source)
	node := &basetypes.Node{
		Kind:      basetypes.KindImport,
		Name:      info.displayName,
		FilePath:  em.FilePath,
		StartLine: line,
		EndLine:   line,
		Language:  basetypes.LanguageRust,
		Meta:      meta,
		StartCol:  def.StartCol,
		EndCol:    def.EndCol,
	}
	em.PrepareNode(node)
	em.Result.AddNode(em.PrepareNode(node))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: info.path, Name: info.importedName, ImportType: basetypes.ImportTypeModule, Alias: info.alias, IsResolved: true}
	basetypes.ApplyParserContextToToNode(&toNode, em.Context)
	edge := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeImports, em.FilePath, line)
	edge.Source = info.source
	edge.Meta = map[string]any{
		basetypes.MetaImportedName: info.importedName,
		basetypes.MetaImportPath:   rustImportModulePath(info.path, info.importedName),
	}
	if info.alias != "" {
		edge.Alias = info.alias
	}
	localName := info.alias
	if localName == "" {
		localName = info.importedName
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		ImportPath: rustImportModulePath(info.path, info.importedName),
		LocalName:  localName, ImportedName: info.importedName,
		StartLine: line, StartCol: def.StartCol,
		BindingKind:      basetypes.ImportBindingKindParser,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Confidence:       basetypes.ImportBindingConfidenceExact,
	})
	em.Result.AddEdge(em.PrepareEdge(edge))
}

func rustImportModulePath(path, importedName string) string {
	suffix := "::" + importedName
	if importedName != "" && strings.HasSuffix(path, suffix) {
		return strings.TrimSuffix(path, suffix)
	}
	return path
}
