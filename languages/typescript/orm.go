package typescript

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- ORM 检测逻辑 ---

// detectTypeScriptORMModel 检测 TypeORM 实体模型
func (h *TSHandler) detectTypeScriptORMModel(classNode *sitter.Node, src []byte, classID string, className, filePath string, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if classNode == nil {
		return
	}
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
	tableID := tsOrmTableNodeID(tableName, pc)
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
		basetypes.ApplyParserContextToNode(node, pc)
		result.AddNode(node)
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
	edge := basetypes.MakeEdge(classID, toNode, basetypes.EdgeModelsTable, filePath, startLine)
	edge.Origin = basetypes.OriginASTResolved
	edge.Meta = meta
	basetypes.ApplyParserContextToEdge(edge, pc)
	result.AddEdge(edge)
}

// tsEntityDecoratorTableName 扫描类装饰器获取 @Entity 表名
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

// tsEntityStringArg 获取字符串字面量内容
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

// tsObjectStringField 获取对象字面量中的字符串字段值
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

// tsDefaultGormTableName 生成默认表名（蛇形 + 复数）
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

// tsOrmTableNodeID 生成表节点 ID
func tsOrmTableNodeID(tableName string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindTable, Name: tableName, PkgName: "orm", IsResolved: true},
		pc,
	)
}

// tsOrmTableNodeAlreadyEmitted 检查表节点是否已发射
func tsOrmTableNodeAlreadyEmitted(result *basetypes.ExtractionResult, tableID string) bool {
	for _, n := range result.Nodes {
		if n.ID == tableID {
			return true
		}
	}
	return false
}
