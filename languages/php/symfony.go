package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

func emitSymfonyRoutes(root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	funcRanges := langutils2.BuildFuncRanges(result)
	walkPhpNodes(root, func(n *sitter.Node) bool {
		if n == nil || (n.Type() != "method_declaration" && n.Type() != "function_definition") {
			return true
		}
		attrs := collectPHPAttributes(n, src)
		var routePath string
		var routeName string
		var routeMethods string
		for _, attr := range attrs {
			rawName := attr.name
			if strings.HasPrefix(rawName, "\\") {
				rawName = rawName[1:]
			}
			if rawName == "Route" || rawName == "Symfony\\Component\\Routing\\Annotation\\Route" {
				if p, ok := attr.args["path"]; ok && p != "" {
					routePath = p
				} else if p, ok := attr.args["value"]; ok && p != "" {
					routePath = p
				} else if p := phpExtractFirstAttributeValue(attr.raw); p != "" {
					routePath = p
				}
				if n, ok := attr.args["name"]; ok {
					routeName = n
				}
				if m, ok := attr.args["methods"]; ok {
					routeMethods = m
				}
			}
		}
		if routePath == "" {
			return true
		}
		routeMethodStr := routeMethods
		if routeMethodStr == "" {
			routeMethodStr = "ANY"
		}
		nameNode := n.ChildByFieldName("name")
		handlerName := ""
		if nameNode != nil {
			handlerName = nameNode.Content(src)
		}
		line := int(n.StartPoint().Row) + 1
		callerID := langutils2.FindEnclosingFunc(funcRanges, line)
		if callerID == "" {
			callerID = filePath
		}
		routeID := string(basetypes.MakeToNodeEVENT("symfony", routePath).ToNodeID())
		var exists bool
		for _, existing := range result.Nodes {
			if string(existing.ID) == routeID {
				exists = true
				break
			}
		}
		if !exists {
			result.Nodes = append(result.Nodes, &basetypes.Node{
				ID:        basetypes.NodeString(routeID),
				Kind:      basetypes.KindEvent,
				Name:      routeMethodStr + " " + routePath,
				FilePath:  filePath,
				Language:  basetypes.LanguagePHP,
				StartLine: line,
				EndLine:   line,
				Meta: map[string]any{
					basetypes.MetaEventKind:  "route",
					basetypes.MetaPath:       routePath,
					basetypes.MetaHTTPMethod: routeMethodStr,
					basetypes.MetaFramework:  "symfony",
				},
			})
			result.Edges = append(result.Edges, &basetypes.Edge{
				From:       basetypes.NodeString(filePath),
				To:         basetypes.NodeString(routeID),
				Kind:       basetypes.EdgeDefines,
				SourceFile: filePath,
				Line:       line,
				Origin:     basetypes.OriginASTInferred,
			})
		}
		if callerID != "" {
			toNode := langutils2.BuildSymbolToNode(handlerName, basetypes.LanguagePHP, basetypes.KindMethod)
			meta := map[string]any{
				"via":                     "symfony.route",
				basetypes.MetaRouteMethod: routeMethodStr,
				basetypes.MetaRoutePath:   routePath,
				basetypes.MetaFramework:   "symfony",
			}
			if routeName != "" {
				meta["route_name"] = routeName
			}
			result.Edges = append(result.Edges, basetypes.MakeEdgeWithMeta(
				basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, filePath, line, meta,
			))
		}
		return true
	})
}

func emitSymfonyDoctrineEntities(root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	walkPhpNodes(root, func(n *sitter.Node) bool {
		if n == nil || n.Type() != "class_declaration" {
			return true
		}
		attrs := collectPHPAttributes(n, src)
		var isEntity bool
		var tableName string
		for _, attr := range attrs {
			rawName := attr.name
			if strings.HasPrefix(rawName, "\\") {
				rawName = rawName[1:]
			}
			if rawName == "Entity" || rawName == "Doctrine\\ORM\\Mapping\\Entity" ||
				rawName == "ORM\\Entity" {
				isEntity = true
			}
			if rawName == "Table" || rawName == "Doctrine\\ORM\\Mapping\\Table" ||
				rawName == "ORM\\Table" {
				if t, ok := attr.args["name"]; ok && t != "" {
					tableName = t
				}
			}
		}
		if !isEntity {
			return true
		}
		nameNode := n.ChildByFieldName("name")
		className := ""
		if nameNode != nil {
			className = nameNode.Content(src)
		}
		if className == "" {
			return true
		}
		if tableName == "" {
			tableName = phpDefaultTableName(className)
		}
		if tableName == "" {
			tableName = phpDefaultTableName(className)
		}
		for _, attr := range attrs {
			rawName := attr.name
			if strings.HasPrefix(rawName, "\\") {
				rawName = rawName[1:]
			}
			if rawName == "Table" || rawName == "Doctrine\\ORM\\Mapping\\Table" || rawName == "ORM\\Table" {
				if n := phpExtractNamedAttributeValue(attr.raw, "name"); n != "" {
					tableName = strings.Trim(n, " \"'`)]")
				} else if n := phpExtractFirstAttributeValue(attr.raw); n != "" {
					tableName = strings.Trim(n, " \"'`)]")
				}
			}
		}
		tableID := string(basetypes.MakeToNodeDB(tableName, "orm").ToNodeID())
		var tableExists bool
		for _, existing := range result.Nodes {
			if string(existing.ID) == tableID {
				tableExists = true
				break
			}
		}
		if !tableExists {
			result.Nodes = append(result.Nodes, &basetypes.Node{
				ID:        basetypes.NodeString(tableID),
				Kind:      basetypes.KindTable,
				Name:      tableName,
				FilePath:  filePath,
				Language:  basetypes.LanguagePHP,
				StartLine: int(n.StartPoint().Row) + 1,
				EndLine:   int(n.EndPoint().Row) + 1,
				Meta: map[string]any{
					basetypes.MetaDialect: "orm",
					basetypes.MetaSchema:  "",
					basetypes.MetaSource:  "php-doctrine",
				},
			})
		}
		classID := basetypes.BuildNodeID(filePath, int(n.StartPoint().Row)+1, 0, basetypes.KindType, className)
		line := int(n.StartPoint().Row) + 1
		result.Edges = append(result.Edges, &basetypes.Edge{
			From:       classID,
			To:         basetypes.NodeString(tableID),
			Kind:       basetypes.EdgeModelsTable,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTInferred,
			Meta: map[string]any{
				basetypes.MetaORM:        "doctrine",
				basetypes.MetaBinding:    "attribute",
				basetypes.MetaTableName:  tableName,
				basetypes.MetaDerivation: "attribute",
			},
		})
		return true
	})
}

func phpDefaultTableName(className string) string {
	if className == "" {
		return ""
	}
	var b strings.Builder
	for i, r := range className {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteByte(byte(r - 'A' + 'a'))
		} else {
			b.WriteRune(r)
		}
	}
	name := b.String()
	if strings.HasSuffix(name, "y") && len(name) > 1 {
		prev := name[len(name)-2]
		if prev != 'a' && prev != 'e' && prev != 'i' && prev != 'o' && prev != 'u' {
			return name[:len(name)-1] + "ies"
		}
	}
	if strings.HasSuffix(name, "s") || strings.HasSuffix(name, "x") || strings.HasSuffix(name, "z") ||
		strings.HasSuffix(name, "ch") || strings.HasSuffix(name, "sh") {
		return name + "es"
	}
	return name + "s"
}
