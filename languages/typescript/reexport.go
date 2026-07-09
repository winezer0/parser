package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: reexportNodeID, Kind: basetypes.KindImport, Name: path,
		FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguageTypeScript,
		Meta: map[string]any{basetypes.MetaPath: path, basetypes.MetaIsExternal: !strings.HasPrefix(path, "."), basetypes.MetaIsReexport: true},
	})
	em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(em.FileID, basetypes.ToNode{ID: reexportNodeID, IsResolved: true}, basetypes.EdgeContains, em.FilePath, line, fromUID))
	em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(em.FileID, langutils.BuildImportToNode(path, basetypes.LanguageTypeScript, basetypes.ImportTypeModule), basetypes.EdgeImports, em.FilePath, line, fromUID))
}
