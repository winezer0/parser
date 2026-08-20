package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

func (h *TSHandler) emitReExport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	pathCap := m.Captures["reexport.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"'`")
	line := pathCap.StartLine + 1
	importSource := tsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	reexportNodeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       path,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	node := &basetypes.Node{
		ID: reexportNodeID, Kind: basetypes.KindImport, Name: path,
		FilePath: em.FilePath, StartLine: line, StartCol: 0, EndLine: line, EndCol: 0, Language: basetypes.LanguageTypeScript,
		Meta: basetypes.ApplyImportSourceMeta(map[string]any{basetypes.MetaPath: path, basetypes.MetaIsReexport: true}, importSource),
	}
	em.Result.AddNode(em.PrepareNode(node))
	containsToNode := basetypes.ToNode{ID: reexportNodeID, IsResolved: true}
	containsEdge := basetypes.MakeEdge(em.FileID, containsToNode, basetypes.EdgeContains, em.FilePath, line)
	em.Result.AddEdge(em.PrepareEdge(containsEdge))
	toNode2 := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: path, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageTypeScript, IsResolved: false}
	reexportEdge := basetypes.MakeEdge(em.FileID, toNode2, basetypes.EdgeReExports, em.FilePath, line)
	reexportEdge.Source = importSource
	em.Result.AddEdge(em.PrepareEdge(reexportEdge))
}
