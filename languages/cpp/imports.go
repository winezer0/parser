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
	importID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       path,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   pathCap.StartCol,
		PkgName:    path,
		ImportType: basetypes.ImportTypeFile,
		Language:   basetypes.LanguageCpp,
		IsResolved: true,
	}, em.Context)
	node := &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: displayName,
		FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguageCpp, PkgName: path,
		Meta:     basetypes.ApplyImportSourceMeta(map[string]any{basetypes.MetaPath: path}, importSource),
		StartCol: pathCap.StartCol, EndCol: pathCap.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	containsEdge := &basetypes.Edge{
		From: em.FileID, To: importID, Kind: basetypes.EdgeContains, SourceFile: em.FilePath, Line: line,
	}
	em.Result.AddEdge(em.PrepareEdge(containsEdge)) //TODO containsEdge seems to be duplicated
	importsEdge := &basetypes.Edge{
		From: em.FileID, To: importID, Kind: basetypes.EdgeImports, Source: importSource, SourceFile: em.FilePath, Line: line,
	}
	em.Result.AddEdge(em.PrepareEdge(importsEdge))
}
func cppIncludeSource(rawPath string) string {
	if strings.HasPrefix(strings.TrimSpace(rawPath), "\"") {
		return basetypes.SourceLocal
	}
	return basetypes.SourceStd
}
