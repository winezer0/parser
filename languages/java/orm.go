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

// ormTableNode returns an already emitted table node with the requested name.
func ormTableNode(result *basetypes.ExtractionResult, tableName string) *basetypes.Node {
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindTable && n.Name == tableName {
			return n
		}
	}
	return nil
}

type javaORMModel struct {
	tableName string
	line      int
	meta      map[string]any
}

// detectJavaORMModel detects JPA entity models
func detectJavaORMModel(classNode *sitter.Node, src []byte, className string) []javaORMModel {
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
	return []javaORMModel{{
		tableName: tableName,
		line:      startLine,
		meta: map[string]any{
			basetypes.MetaORM:        "jpa",
			basetypes.MetaBinding:    "annotation",
			basetypes.MetaTableName:  tableName,
			basetypes.MetaDerivation: derivation,
			basetypes.MetaSourceAttr: source,
		},
	}}
}

// emitJavaORMEdges emits ORM edges and table nodes
func (h *JavaHandler) emitJavaORMEdges(classNode *sitter.Node, src []byte, classID, className string, em *tsemitter.NodeEmitter) {
	result := em.Result
	models := detectJavaORMModel(classNode, src, className)
	for _, model := range models {
		table := ormTableNode(result, model.tableName)
		if table == nil {
			node := &basetypes.Node{
				Kind:      basetypes.KindTable,
				Name:      model.tableName,
				FilePath:  em.FilePath,
				Language:  basetypes.LanguageJava,
				StartLine: model.line, EndLine: int(classNode.EndPoint().Row) + 1,
				Meta: map[string]any{
					basetypes.MetaDialect: "orm",
					basetypes.MetaSchema:  "",
					basetypes.MetaSource:  "java-orm",
				},
			}
			node = em.PrepareNode(node)
			result.AddNode(node)
			table = node
		}
		edge := em.Edge(tsemitter.EdgeSpec{
			From: classID,
			To:   basetypes.ToNode{ID: table.ID, IsResolved: true},
			Kind: basetypes.EdgeModelsTable,
			Line: model.line,
		})
		edge.Meta = model.meta
		result.AddEdge(edge)
	}
}
