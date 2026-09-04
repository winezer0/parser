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
	tableName, source, hasEntity := tsEntityDecoratorTableName(classNode, src)
	if !hasEntity {
		return
	}
	derivation := "convention"
	if tableName != "" {
		derivation = "override"
	} else {
		tableName = tsDefaultGormTableName(className)
	}
	if tableName == "" {
		return
	}
	tableID := tsOrmTableNodeID(tableName, em.Context)
	if !tsOrmTableNodeAlreadyEmitted(result, tableID) {
		node := &basetypes.Node{
			ID:        tableID,
			Kind:      basetypes.KindTable,
			Name:      tableName,
			FilePath:  filePath,
			StartLine: int(classNode.StartPoint().Row) + 1,
			StartCol:  int(classNode.StartPoint().Column),
			EndLine:   int(classNode.EndPoint().Row) + 1,
			EndCol:    int(classNode.EndPoint().Column),
			Language:  basetypes.LanguageTypeScript,
			Meta: map[string]any{
				basetypes.MetaDialect: "orm",
				basetypes.MetaSchema:  "",
				basetypes.MetaSource:  "typescript-orm",
			},
		}
		result.AddNode(em.PrepareNode(node))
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
	edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeModelsTable, Line: startLine, Meta: meta})
	edge.Origin = basetypes.OriginASTResolved
	result.AddEdge(em.PrepareEdge(edge))
}

// tsEntityDecoratorTableName scans class decorators to get the @Entity table name
func tsEntityDecoratorTableName(classNode *sitter.Node, src []byte) (string, string, bool) {
	for _, dec := range classDecorators(classNode) {
		call := nestDecoratorCall(dec)
		if call == nil {
			continue
		}
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Type() != "identifier" || fn.Content(src) != "Entity" {
			continue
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
				return tsEntityStringArg(arg, src), "@Entity(name)", true
			case "object":
				if name := tsObjectStringField(arg, src, "name"); name != "" {
					return name, "@Entity({name})", true
				}
				return "", "", true
			}
		}
		return "", "", true
	}
	return "", "", false
}

// tsEntityStringArg gets the string literal content
func tsEntityStringArg(node *sitter.Node, src []byte) string {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c != nil && c.Type() == "string_fragment" {
			return c.Content(src)
		}
	}
	raw := node.Content(src)
	return strings.Trim(raw, "\"'`")
}

// tsObjectStringField gets the string field value from an object literal
func tsObjectStringField(obj *sitter.Node, src []byte, key string) string {
	keyRE := regexp.MustCompile(`^\s*` + regexp.QuoteMeta(key) + `\s*:\s*$`)
	for i := 0; i < int(obj.NamedChildCount()); i++ {
		pair := obj.NamedChild(i)
		if pair == nil || (pair.Type() != "pair" && pair.Type() != "property_name_value_pair") {
			continue
		}
		keyNode := pair.ChildByFieldName("key")
		valueNode := pair.ChildByFieldName("value")
		if keyNode == nil || valueNode == nil {
			continue
		}
		keyText := strings.TrimSpace(keyNode.Content(src))
		if keyText != key && !keyRE.MatchString(keyText+":") {
			continue
		}
		if valueNode.Type() == "string" {
			return tsEntityStringArg(valueNode, src)
		}
	}
	return ""
}

// tsDefaultGormTableName generates the default table name (snake_case + plural)
func tsDefaultGormTableName(className string) string {
	if className == "" {
		return ""
	}
	var result strings.Builder
	for i, r := range className {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	name := strings.ToLower(result.String())
	if strings.HasSuffix(name, "s") {
		name += "es"
	} else if strings.HasSuffix(name, "y") {
		name = name[:len(name)-1] + "ies"
	} else {
		name += "s"
	}
	return name
}

// tsOrmTableNodeID generates the table node ID
func tsOrmTableNodeID(tableName string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindTable, Name: tableName, PkgName: "orm", IsResolved: true},
		pc,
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
