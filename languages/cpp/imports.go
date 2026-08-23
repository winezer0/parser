package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

func (h *CppHandler) emitInclude(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	pathCap := m.Captures["include.path"]
	if pathCap == nil {
		return
	}
	rawPath := strings.TrimSpace(pathCap.Text)
	path := strings.Trim(rawPath, "\"<>")
	line := pathCap.StartLine + 1
	importSource := cppIncludeSource(rawPath)
	path, importSource = em.ApplyImportContext(path, importSource)
	displayName := path
	if i := strings.LastIndex(path, "/"); i >= 0 {
		displayName = path[i+1:]
	}
	node := &basetypes.Node{
		Kind: basetypes.KindImport, Name: displayName,
		FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguageCpp, PkgName: path,
		Meta:     basetypes.ApplyImportSourceMeta(map[string]any{basetypes.MetaPath: path}, importSource),
		StartCol: pathCap.StartCol, EndCol: pathCap.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
		Kind: basetypes.EdgeContains, Line: line,
	}))
	importTarget := basetypes.ToNode{
		NodeKind: basetypes.KindImport, Name: path, PkgName: path,
		ImportType: basetypes.ImportTypeFile, Language: basetypes.LanguageCpp,
		IsResolved: false,
	}
	basetypes.ApplyParserContextToToNode(&importTarget, em.Context)
	importsEdge := basetypes.MakeEdge(em.FileID, importTarget, basetypes.EdgeImports, em.FilePath, line)
	importsEdge.Source = importSource
	importsEdge.Meta = basetypes.ApplyImportSourceMeta(map[string]any{basetypes.MetaPath: path}, importSource)
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		ImportPath: path, LocalName: path, ImportedName: path,
		StartLine: line, StartCol: pathCap.StartCol,
		BindingKind: basetypes.ImportBindingKindSideEffect,
	})
	em.Result.AddEdge(em.PrepareEdge(importsEdge))
}
func cppIncludeSource(rawPath string) string {
	if strings.HasPrefix(strings.TrimSpace(rawPath), "\"") {
		return basetypes.SourceLocal
	}
	return basetypes.SourceStd
}
