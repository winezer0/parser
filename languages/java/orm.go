package java

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaAnnotationStringArg parses key = "value" pairs in annotation arguments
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

// defaultGormTableName generates a default table name (snake_case + plural)
func defaultGormTableName(className string) string {
	if className == "" {
		return ""
	}
	// Simple snake_case conversion: add underscore before uppercase, convert to lowercase
	var result strings.Builder
	for i, r := range className {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	name := strings.ToLower(result.String())
	// Add plural suffix
	if strings.HasSuffix(name, "s") {
		name += "es"
	} else if strings.HasSuffix(name, "y") {
		name = name[:len(name)-1] + "ies"
	} else {
		name += "s"
	}
	return name
}

// ormTableNodeAlreadyEmitted checks if a table node has already been emitted
func ormTableNodeAlreadyEmitted(result *basetypes.ExtractionResult, tableName string) bool {
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable && n.Name == tableName {
			return true
		}
	}
	return false
}

// detectJavaORMModel detects JPA entity models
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
	startLine := int(classNode.StartPoint().Row) + 1
	out := []*basetypes.Edge{
		{
			From:       classID,
			To:         "",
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

// emitJavaORMEdges emits ORM edges and table nodes
func (h *JavaHandler) emitJavaORMEdges(classNode *sitter.Node, src []byte, classID, className string, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	edges := detectJavaORMModel(classNode, src, classID, className, filePath)
	for _, e := range edges {
		if e == nil {
			continue
		}
		tableName := e.Meta[basetypes.MetaTableName].(string)
		if !ormTableNodeAlreadyEmitted(result, tableName) {
			node := &basetypes.Node{
				Kind:     basetypes.KindTable,
				Name:     tableName,
				FilePath: filePath,
				Language: basetypes.LanguageJava,
				Meta: map[string]any{
					basetypes.MetaDialect: "orm",
					basetypes.MetaSchema:  "",
					basetypes.MetaSource:  "java-orm",
				},
			}
			node = em.PrepareNode(node)
			e.To = node.ID
			result.AddNode(node)
		}
		result.AddEdge(em.PrepareEdge(e))
	}
}
