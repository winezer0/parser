package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- ORM detection logic ---

// detectTypeScriptORMModel detects TypeORM entity models
func (h *TSHandler) detectTypeScriptORMModel(classNode *sitter.Node, src []byte, classID, className string, em *tsemitter.NodeEmitter) {
	if classNode == nil || em == nil || em.Result == nil {
		return
	}
	filePath := em.FilePath
	result := em.Result
	tableName, source, hasEntity := tsEntityDecoratorTableName(classNode, src, result.ImportBindingFacts)
	if !hasEntity {
		return
	}
	derivation := "convention"
	if tableName != "" {
		derivation = "override"
	} else {
		tableName = tsDefaultTypeORMTableName(className)
	}
	if tableName == "" {
		return
	}
	tableID := tsOrmTableNodeID(tableName, em)
	if !tsOrmTableNodeAlreadyEmitted(result, tableID) {
		result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			ID: tableID, Kind: basetypes.KindTable, Name: tableName, FilePath: filePath,
			StartLine: int(classNode.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(classNode.StartPoint().Column),
			EndLine: int(classNode.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(classNode.EndPoint().Column),
			Language: basetypes.LanguageTypeScript,
			Meta:     map[string]any{basetypes.MetaDialect: "orm", basetypes.MetaSchema: "", basetypes.MetaSource: "typescript-orm"},
		}))
	}
	startLine := int(classNode.StartPoint().Row) + 1
	meta := map[string]any{
		basetypes.MetaORM:        "typeorm",
		basetypes.MetaBinding:    "decorator",
		basetypes.MetaTableName:  tableName,
		basetypes.MetaDerivation: derivation,
	}
	if source != "" {
		meta[basetypes.MetaSourceAttr] = source
	}
	toNode := basetypes.ToNode{ID: tableID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeModelsTable, Line: startLine, Meta: meta, Origin: basetypes.OriginASTResolved})

	result.AddEdge(edge)
}

// tsEntityDecoratorTableName scans class decorators to get the @Entity table name
func tsEntityDecoratorTableName(classNode *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) (string, string, bool) {
	for _, dec := range classDecorators(classNode) {
		call := nestDecoratorCall(dec)
		if call == nil {
			continue
		}
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Type() != "identifier" || !tsImportedEntity(fn.Content(src), imports) || !tsImportVisibleAtCall(call, fn.Content(src), src) {
			continue
		}
		if call.Type() != "call_expression" {
			return "", "", true
		}
		argsNode := call.ChildByFieldName("arguments")
		if argsNode == nil {
			return "", "", true
		}
		for i := 0; i < int(argsNode.NamedChildCount()); i++ {
			arg := argsNode.NamedChild(i)
			if arg == nil {
				continue
			}
			switch arg.Type() {
			case "string":
				name := tsStaticStringArg(arg, src)
				return name, "@Entity(name)", name != ""
			case "object":
				if name := tsObjectStringField(arg, src, "name"); name != "" {
					return name, "@Entity({name})", true
				}
				if arg.NamedChildCount() == 0 {
					return "", "", true
				}
				return "", "", false
			}
			return "", "", false
		}
		return "", "", true
	}
	return "", "", false
}

// tsImportedEntity requires the decorator's local name to bind to TypeORM Entity.
func tsImportedEntity(local string, imports []basetypes.ImportBindingFact) bool {
	for _, fact := range imports {
		if fact.RawImportPath == "typeorm" && fact.ImportedName == "Entity" && fact.LocalName == local {
			return true
		}
	}
	return false
}

// tsObjectStringField gets the string field value from an object literal
func tsObjectStringField(obj *sitter.Node, src []byte, key string) string {
	value := tsRouteObjectField(obj, src, key)
	if value != nil && value.Type() == "string" {
		return tsStaticStringArg(value, src)
	}
	return ""
}

// tsDefaultTypeORMTableName follows TypeORM's default snake_case class naming.
func tsDefaultTypeORMTableName(className string) string {
	if className == "" {
		return ""
	}
	acronymBoundary := regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
	wordBoundary := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	name := acronymBoundary.ReplaceAllString(className, `${1}_${2}`)
	return strings.ToLower(wordBoundary.ReplaceAllString(name, `${1}_${2}`))
}

// tsOrmTableNodeID generates the table node ID
func tsOrmTableNodeID(tableName string, em *tsemitter.NodeEmitter) string {
	return em.ToNodeID(
		basetypes.ToNode{NodeKind: basetypes.KindTable, Name: tableName, PkgName: "orm", IsResolved: true},
	)
}

// tsOrmTableNodeAlreadyEmitted checks if the table node has already been emitted
func tsOrmTableNodeAlreadyEmitted(result *basetypes.ExtractionResult, tableID string) bool {
	for _, n := range result.Nodes {
		if n.ID == tableID {
			return true
		}
	}
	return false
}
