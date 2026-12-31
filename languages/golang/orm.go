package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *GoHandler) detectGoORMModel(structNode *sitter.Node, src []byte, ownerID, ownerName string, em *tsemitter.NodeEmitter) {
	if structNode == nil {
		return
	}
	fieldList := goStructFieldList(structNode)
	if fieldList == nil {
		return
	}
	hasGormTag := structFieldHasGormTag(fieldList, src)
	embedsGormModel := structFieldEmbedsGormModel(fieldList, src)
	hasExplicitName := false
	if !hasGormTag && !embedsGormModel {
		return
	}
	startLine := int(structNode.StartPoint().Row) + 1
	tableName := ownerName
	if !hasExplicitName {
		tableName = defaultGormTableName(ownerName)
	}
	tableID := ormTableNodeID(tableName, em)
	if ormTableNodeAlreadyEmitted(em.Result, tableID) {
		return
	}
	binding := "gorm"
	if hasExplicitName {
		binding = "explicit"
	} else if embedsGormModel {
		binding = "gorm-embed"
	} else {
		binding = "tag"
	}
	em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
		ID: tableID, Kind: basetypes.KindTable, Name: tableName,
		FilePath: firstFilePath(em.Result), Language: basetypes.LanguageGo,
		StartLine: startLine, EndLine: int(structNode.EndPoint().Row) + 1,
		Meta: map[string]any{basetypes.MetaORM: "gorm", basetypes.MetaTableName: tableName, basetypes.MetaDerivation: binding, basetypes.MetaSource: "go-orm", basetypes.MetaDialect: "orm"},
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: ownerID, To: basetypes.ToNode{ID: tableID, IsResolved: true}, Kind: basetypes.EdgeModelsTable,
		SourceFile: em.FilePath, Line: startLine, Origin: basetypes.OriginASTResolved,
		Meta: map[string]any{basetypes.MetaORM: "gorm", basetypes.MetaBinding: binding, basetypes.MetaTableName: tableName, basetypes.MetaDerivation: "convention", basetypes.MetaDialect: "orm"},
	}))
}
