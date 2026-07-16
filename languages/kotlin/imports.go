package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
)

type kotlinAliasMap map[string]string

type kotlinImportInfo struct {
	path         string
	importedName string
	displayName  string
	alias        string
	isExternal   bool
}

// emitImport 发射导入节点与导入边。
func (h *KtHandler) emitImport(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, aliases kotlinAliasMap) {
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
	meta := map[string]any{basetypes.MetaPath: info.path, basetypes.MetaIsExternal: info.isExternal}
	if info.alias != "" {
		meta["alias"] = info.alias
	}
	importID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       info.displayName,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}.ToNodeID()
	node := &basetypes.Node{ID: importID, Kind: basetypes.KindImport, Name: info.displayName, FilePath: em.FilePath, StartLine: line, StartCol: def.StartCol, EndLine: line, EndCol: def.EndCol, Language: basetypes.LanguageKotlin, Meta: meta}
	em.AddNodeObj(node)
	toNode1 := basetypes.ToNode{ID: importID, IsResolved: true}
	edge1 := basetypes.MakeEdge(em.FileID, toNode1, basetypes.EdgeContains, em.FilePath, line)
	em.AddEdgeObj(edge1)
	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: info.path, Name: info.importedName, ImportType: basetypes.ImportTypeModule, Alias: info.alias, IsResolved: true}
	if info.alias == "" {
		toNode = basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: info.path, Name: info.importedName, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageKotlin, IsResolved: false}
	}
	edge := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeImports, em.FilePath, line)
	if info.alias != "" {
		edge.Alias = info.alias
	}
	em.AddEdgeObj(edge)
}

func parseKotlinImport(text string) kotlinImportInfo {
	raw := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "import"))
	if raw == "" {
		return kotlinImportInfo{}
	}
	info := kotlinImportInfo{isExternal: !strings.HasPrefix(raw, ".") && !strings.HasPrefix(raw, "kotlin.") && !strings.HasPrefix(raw, "java.")}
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
	return info
}
