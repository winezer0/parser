package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *PhpHandler) emitSymfonyRoutes(src []byte, filePath string, em *basetypes.NodeEmitter) {
	root := em.Root
	funcRanges := langutils.BuildFuncRanges(em.Result)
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
		callerID := langutils.FindEnclosingFunc(funcRanges, line)
		if callerID == "" {
			callerID = filePath
		}
		routeID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Language: "symfony", Name: routePath, IsResolved: true}.ToNodeID()
		var exists bool
		for _, existing := range em.Result.Nodes {
			if existing.ID == routeID {
				exists = true
				break
			}
		}
		if !exists {
			canonical, paramNames := basetypes.NormalizeRoutePath(routePath)
			contractID := basetypes.BuildContractID("http", routeMethodStr, canonical)
			meta := map[string]any{
				basetypes.MetaEventKind:   "route",
				basetypes.MetaPath:        canonical,
				basetypes.MetaHTTPMethod:  routeMethodStr,
				basetypes.MetaFramework:   "symfony",
				basetypes.MetaContractID:  contractID,
			}
			if len(paramNames) > 0 {
				meta[basetypes.MetaPathParams] = paramNames
			}
			node := &basetypes.Node{
				ID: routeID, Kind: basetypes.KindEvent, Name: canonical,
				FilePath: filePath, Language: basetypes.LanguagePHP,
				StartLine: line, EndLine: line, Meta: meta,
			}
			em.AddNodeObj(node)
			edge := &basetypes.Edge{
				From:       filePath,
				To:         routeID,
				Kind:       basetypes.EdgeDefines,
				SourceFile: filePath,
				Line:       line,
				Origin:     basetypes.OriginASTInferred,
			}
			em.AddEdgeObj(edge)
		}
		if callerID != "" {
			toNode := basetypes.ToNode{Name: handlerName, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
			meta := map[string]any{
				basetypes.MetaVia:         "symfony.route",
				basetypes.MetaRouteMethod: routeMethodStr,
				basetypes.MetaRoutePath:   routePath,
				basetypes.MetaFramework:   "symfony",
			}
			if routeName != "" {
				meta["route_name"] = routeName //TODO 硬编码的Meta
			}
			edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, line, meta)
			em.AddEdgeObj(edge)
		}
		return true
	})
}

func (h *PhpHandler) emitSymfonyDoctrineEntities(root *sitter.Node, src []byte, filePath string, em *basetypes.NodeEmitter) {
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
		tableID := 	basetypes.ToNode{NodeKind: basetypes.KindTable, Name: tableName, PkgName: "orm", IsResolved: true}.ToNodeID()
		var tableExists bool
		for _, existing := range em.Result.Nodes {
			if existing.ID == tableID {
				tableExists = true
				break
			}
		}
		if !tableExists {
			node := &basetypes.Node{
				ID:        tableID,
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
			}
			em.AddNodeObj(node)
		}
		classID := basetypes.ToNode{
			FilePath:   filePath,
			Name:       className,
			NodeKind:   basetypes.KindType,
			StartLine:  int(n.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    "",
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID()
		line := int(n.StartPoint().Row) + 1
		edge := &basetypes.Edge{
			From:       classID,
			To:         tableID,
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
		}
		em.AddEdgeObj(edge)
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
