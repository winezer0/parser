package java

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaAnnotationStringArg 解析注解参数中的 key = "value" 对
func javaAnnotationStringArg(args, key string) string {
	if args == "" || key == "" {
		return ""
	}
	re := regexp.MustCompile(regexp.QuoteMeta(key) + `\s*=\s*"([^"]*)"`)
	m := re.FindStringSubmatch(args)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// defaultGormTableName 生成默认的表名（蛇形 + 复数）
func defaultGormTableName(className string) string {
	if className == "" {
		return ""
	}
	// 简单的蛇形转换：大写字母前加下划线，转小写
	var result strings.Builder
	for i, r := range className {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	name := strings.ToLower(result.String())
	// 添加复数后缀
	if strings.HasSuffix(name, "s") {
		name += "es"
	} else if strings.HasSuffix(name, "y") {
		name = name[:len(name)-1] + "ies"
	} else {
		name += "s"
	}
	return name
}

// ormTableNodeID 生成表节点 ID
func ormTableNodeID(tableName string) string {
	return string(basetypes.MakeToNodeDB(tableName, "orm").ToNodeID())
}

// ormTableNodeAlreadyEmitted 检查表节点是否已发射
func ormTableNodeAlreadyEmitted(result *basetypes.ExtractionResult, tableID string) bool {
	for _, n := range result.Nodes {
		if n.ID == basetypes.NodeString(tableID) {
			return true
		}
	}
	return false
}

// detectJavaORMModel 检测 JPA 实体模型
func detectJavaORMModel(classNode *sitter.Node, src []byte, classID, className, filePath string) []*basetypes.Edge {
	if classNode == nil {
		return nil
	}
	annotations := javaCollectAnnotations(classNode, src)
	hasEntity := false
	tableName := ""
	source := ""
	for _, ann := range annotations {
		switch ann.name {
		case "Entity":
			hasEntity = true
			if name := javaAnnotationStringArg(ann.args, "name"); name != "" && tableName == "" {
				tableName = name
				source = "@Entity(name)"
			}
		case "Table":
			if name := javaAnnotationStringArg(ann.args, "name"); name != "" {
				tableName = name
				source = "@Table(name)"
			}
		}
	}
	if !hasEntity {
		return nil
	}
	derivation := "convention"
	if tableName != "" {
		derivation = "override"
	} else {
		tableName = defaultGormTableName(className)
	}
	if tableName == "" {
		return nil
	}
	tableID := ormTableNodeID(tableName)
	startLine := int(classNode.StartPoint().Row) + 1
	out := []*basetypes.Edge{
		{
			From:       basetypes.NodeString(classID),
			To:         basetypes.NodeString(tableID),
			Kind:       basetypes.EdgeModelsTable,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
			Meta: map[string]any{
				basetypes.MetaORM:        "jpa",
				basetypes.MetaBinding:    "annotation",
				basetypes.MetaTableName:  tableName,
				basetypes.MetaDerivation: derivation,
				basetypes.MetaSourceAttr: source,
			},
		},
	}
	return out
}

// emitJavaORMEdges 发射 ORM 边和表节点
func emitJavaORMEdges(classNode *sitter.Node, src []byte, classID, className, filePath string, result *basetypes.ExtractionResult) {
	edges := detectJavaORMModel(classNode, src, classID, className, filePath)
	for _, e := range edges {
		if e == nil {
			continue
		}
		if !ormTableNodeAlreadyEmitted(result, string(e.To)) {
			tableName := e.Meta[basetypes.MetaTableName].(string)
			result.Nodes = append(result.Nodes, &basetypes.Node{
				ID:       e.To,
				Kind:     basetypes.KindTable,
				Name:     tableName,
				FilePath: filePath,
				Language: basetypes.LanguageJava,
				Meta: map[string]any{
					basetypes.MetaDialect: "orm",
					basetypes.MetaSchema:  "",
					basetypes.MetaSource:  "java-orm",
				},
			})
		}
		result.Edges = append(result.Edges, e)
	}
}
