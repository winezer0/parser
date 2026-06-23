package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func detectGoORMModel(structNode *sitter.Node, src []byte, ownerID, ownerName string, em *basetypes.NodeEmitter) {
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
	tableID := ormTableNodeID(tableName)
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
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: basetypes.NodeString(tableID), Kind: basetypes.KindTable, Name: tableName,
		FilePath: firstFilePath(em.Result), Language: basetypes.LanguageGo,
		Meta: map[string]any{basetypes.MetaORM: "gorm", basetypes.MetaTableName: tableName, basetypes.MetaDerivation: binding, basetypes.MetaSource: "go-orm", basetypes.MetaDialect: "orm"},
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: basetypes.NodeString(ownerID), To: basetypes.NodeString(tableID), Kind: basetypes.EdgeModelsTable,
		SourceFile: em.FilePath, Line: startLine, Origin: basetypes.OriginASTResolved,
		Meta: map[string]any{basetypes.MetaORM: "gorm", basetypes.MetaBinding: binding, basetypes.MetaTableName: tableName, basetypes.MetaDerivation: "convention", basetypes.MetaDialect: "orm"},
	})
}
