package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
)

func (h *TSHandler) emitReExport(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	pathCap := m.Captures["reexport.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"'`")
	line := pathCap.StartLine + 1
	reexportNodeID := basetypes.BuildNodeID(em.FilePath, line, 0, basetypes.KindImport, path)
	em.Result.AddNode(&basetypes.Node{
		ID: reexportNodeID, Kind: basetypes.KindImport, Name: path,
		FilePath: em.FilePath, StartLine: line, StartCol: 0, EndLine: line, EndCol: 0, Language: basetypes.LanguageTypeScript,
		Meta: map[string]any{basetypes.MetaPath: path, basetypes.MetaIsExternal: !strings.HasPrefix(path, "."), basetypes.MetaIsReexport: true},
	})
	toNode1 := basetypes.ToNode{ID: reexportNodeID, IsResolved: true}
	edge1 := basetypes.MakeEdge(em.FileID, toNode1, basetypes.EdgeContains, em.FilePath, line)
	em.Result.AddEdge(edge1)
	toNode2 := basetypes.MakeToNodeImport(path, basetypes.LanguageTypeScript, basetypes.ImportTypeModule)
	eage2 := basetypes.MakeEdge(em.FileID, toNode2, basetypes.EdgeImports, em.FilePath, line)
	em.Result.AddEdge(eage2)
}
