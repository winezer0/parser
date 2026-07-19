package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// phpSymfonyRoute 保存 Symfony Route 属性解析结果
type phpSymfonyRoute struct {
	path    string
	name    string
	methods string
	handler string
	line    int
}

// phpDoctrineEntity 保存 Doctrine Entity 属性解析结果
type phpDoctrineEntity struct {
	className string
	tableName string
	node      *sitter.Node
	line      int
	endLine   int
}

func (h *PhpHandler) emitSymfonyRoutes(src []byte, filePath string, em *basetypes.NodeEmitter) {
	root := em.Root
	funcRanges := langutils.BuildFuncRanges(em.Result)
	walkPhpNodes(root, func(n *sitter.Node) bool {
		route, ok := phpSymfonyRouteFromNode(n, src)
		if ok {
			h.emitSymfonyRoute(route, filePath, funcRanges, em)
		}
		return true
	})
}

// phpSymfonyRouteFromNode 从函数/方法节点提取 Symfony Route 信息
func phpSymfonyRouteFromNode(n *sitter.Node, src []byte) (phpSymfonyRoute, bool) {
	if n == nil || (n.Type() != "method_declaration" && n.Type() != "function_definition") {
		return phpSymfonyRoute{}, false
	}
	attrs := collectPHPAttributes(n, src)
	routePath, routeName, routeMethods := phpSymfonyRouteAttrs(attrs)
	if routePath == "" {
		return phpSymfonyRoute{}, false
	}
	return phpSymfonyRoute{
		path:    routePath,
		name:    routeName,
		methods: phpSymfonyRouteMethods(routeMethods),
		handler: phpNodeName(n, src),
		line:    int(n.StartPoint().Row) + 1,
	}, true
}

// phpSymfonyRouteAttrs 提取 Route 属性中的路径、名称和方法
func phpSymfonyRouteAttrs(attrs []phpAttribute) (string, string, string) {
	var routePath string
	var routeName string
	var routeMethods string
	for _, attr := range attrs {
		if !isSymfonyRouteAttribute(attr.name) {
			continue
		}
		routePath = phpSymfonyRoutePath(attr)
		if n, ok := attr.args["name"]; ok {
			routeName = n
		}
		if m, ok := attr.args["methods"]; ok {
			routeMethods = m
		}
	}
	return routePath, routeName, routeMethods
}

// isSymfonyRouteAttribute 判断属性是否为 Symfony Route
func isSymfonyRouteAttribute(name string) bool {
	rawName := phpTrimLeadingSlash(name)
	return rawName == "Route" || rawName == "Symfony\\Component\\Routing\\Annotation\\Route"
}

// phpSymfonyRoutePath 提取 Route 路径
func phpSymfonyRoutePath(attr phpAttribute) string {
	if p, ok := attr.args["path"]; ok && p != "" {
		return p
	}
	if p, ok := attr.args["value"]; ok && p != "" {
		return p
	}
	return phpExtractFirstAttributeValue(attr.raw)
}

// phpSymfonyRouteMethods 规范化 Route HTTP 方法
func phpSymfonyRouteMethods(methods string) string {
	if methods == "" {
		return "ANY"
	}
	return methods
}

// emitSymfonyRoute 发射 Symfony Route 事件节点和 handler 调用边
func (h *PhpHandler) emitSymfonyRoute(route phpSymfonyRoute, filePath string, funcRanges []langutils.FuncRange, em *basetypes.NodeEmitter) {
	callerID := langutils.FindEnclosingFunc(funcRanges, route.line)
	if callerID == "" {
		callerID = filePath
	}
	node := h.buildSymfonyRouteNode(route, filePath, em)
	if !phpResultHasNode(em.Result, node.ID) {
		em.Result.AddNode(em.PrepareNode(node))
		em.Result.AddEdge(em.PrepareEdge(phpDefinesEdge(em.FileID, node.ID, filePath, route.line)))
	}
	if callerID != "" {
		em.Result.AddEdge(em.PrepareEdge(phpSymfonyRouteCallEdge(callerID, route, filePath)))
	}
}

// buildSymfonyRouteNode 构造 Symfony Route 事件节点
func (h *PhpHandler) buildSymfonyRouteNode(route phpSymfonyRoute, filePath string, em *basetypes.NodeEmitter) *basetypes.Node {
	canonical, paramNames := basetypes.NormalizeRoutePath(route.path)
	contractID := basetypes.BuildContractID("http", route.methods, canonical)
	meta := map[string]any{
		basetypes.MetaEventKind:  "route",
		basetypes.MetaPath:       canonical,
		basetypes.MetaHTTPMethod: route.methods,
		basetypes.MetaFramework:  "symfony",
		basetypes.MetaContractID: contractID,
	}
	if len(paramNames) > 0 {
		meta[basetypes.MetaPathParams] = paramNames
	}
	node := &basetypes.Node{
		Kind:      basetypes.KindEvent,
		Name:      canonical,
		FilePath:  filePath,
		Language:  basetypes.LanguagePHP,
		StartLine: route.line,
		EndLine:   route.line,
		Meta:      meta,
	}
	basetypes.ApplyParserContextToNode(node, em.Context)
	em.PrepareNode(node)
	return node
}

// phpSymfonyRouteCallEdge 构造 Symfony Route handler 调用边
func phpSymfonyRouteCallEdge(callerID string, route phpSymfonyRoute, filePath string) *basetypes.Edge {
	toNode := basetypes.ToNode{Name: route.handler, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindMethod, IsResolved: false}
	meta := map[string]any{
		basetypes.MetaRouteMethod: route.methods,
		basetypes.MetaRoutePath:   route.path,
		basetypes.MetaFramework:   basetypes.FrameworkSymfony,
	}
	if route.name != "" {
		meta[basetypes.MetaRouteName] = route.name
	}
	edge := basetypes.MakeEdgeWithMeta(callerID, toNode, basetypes.EdgeCalls, filePath, route.line, meta)
	edge.Via = basetypes.ViaSymfonyRoute
	return edge
}

func (h *PhpHandler) emitSymfonyDoctrineEntities(root *sitter.Node, src []byte, filePath string, em *basetypes.NodeEmitter) {
	walkPhpNodes(root, func(n *sitter.Node) bool {
		entity, ok := phpDoctrineEntityFromNode(n, src)
		if ok {
			h.emitDoctrineEntity(entity, filePath, em)
		}
		return true
	})
}

// phpDoctrineEntityFromNode 从类声明中提取 Doctrine Entity 信息
func phpDoctrineEntityFromNode(n *sitter.Node, src []byte) (phpDoctrineEntity, bool) {
	if n == nil || n.Type() != "class_declaration" {
		return phpDoctrineEntity{}, false
	}
	attrs := collectPHPAttributes(n, src)
	isEntity, tableName := phpDoctrineEntityAttrs(attrs)
	if !isEntity {
		return phpDoctrineEntity{}, false
	}
	className := phpNodeName(n, src)
	if className == "" {
		return phpDoctrineEntity{}, false
	}
	tableName = phpDoctrineTableName(attrs, tableName, className)
	return phpDoctrineEntity{
		className: className,
		tableName: tableName,
		node:      n,
		line:      int(n.StartPoint().Row) + 1,
		endLine:   int(n.EndPoint().Row) + 1,
	}, true
}

// phpDoctrineEntityAttrs 提取 Entity/Table 属性基础信息
func phpDoctrineEntityAttrs(attrs []phpAttribute) (bool, string) {
	var isEntity bool
	var tableName string
	for _, attr := range attrs {
		rawName := phpTrimLeadingSlash(attr.name)
		if rawName == "Entity" || rawName == "Doctrine\\ORM\\Mapping\\Entity" || rawName == "ORM\\Entity" {
			isEntity = true
		}
		if isDoctrineTableAttribute(rawName) {
			if t, ok := attr.args["name"]; ok && t != "" {
				tableName = t
			}
		}
	}
	return isEntity, tableName
}

// phpDoctrineTableName 计算 Doctrine 表名，优先使用属性显式值
func phpDoctrineTableName(attrs []phpAttribute, tableName, className string) string {
	if tableName == "" {
		tableName = phpDefaultTableName(className)
	}
	for _, attr := range attrs {
		rawName := phpTrimLeadingSlash(attr.name)
		if !isDoctrineTableAttribute(rawName) {
			continue
		}
		if n := phpExtractNamedAttributeValue(attr.raw, "name"); n != "" {
			tableName = strings.Trim(n, " \"'`)]")
		} else if n := phpExtractFirstAttributeValue(attr.raw); n != "" {
			tableName = strings.Trim(n, " \"'`)]")
		}
	}
	return tableName
}

// emitDoctrineEntity 发射 Doctrine 表节点和模型映射边
func (h *PhpHandler) emitDoctrineEntity(entity phpDoctrineEntity, filePath string, em *basetypes.NodeEmitter) {
	tableID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindTable, Name: entity.tableName, PkgName: "orm", IsResolved: true}, em.Context)
	if !phpResultHasNode(em.Result, tableID) {
		em.Result.AddNode(em.PrepareNode(phpDoctrineTableNode(tableID, entity, filePath)))
	}
	em.Result.AddEdge(em.PrepareEdge(phpDoctrineModelsEdge(entity, tableID, filePath, em)))
}

// phpDoctrineTableNode 构造 Doctrine 表节点
func phpDoctrineTableNode(tableID string, entity phpDoctrineEntity, filePath string) *basetypes.Node {
	return &basetypes.Node{
		ID:        tableID,
		Kind:      basetypes.KindTable,
		Name:      entity.tableName,
		FilePath:  filePath,
		Language:  basetypes.LanguagePHP,
		StartLine: entity.line,
		EndLine:   entity.endLine,
		Meta: map[string]any{
			basetypes.MetaDialect: "orm",
			basetypes.MetaSchema:  "",
			basetypes.MetaSource:  "php-doctrine",
		},
	}
}

// phpDoctrineModelsEdge 构造 Doctrine 类到表的映射边
func phpDoctrineModelsEdge(entity phpDoctrineEntity, tableID string, filePath string, em *basetypes.NodeEmitter) *basetypes.Edge {
	classID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   filePath,
		Name:       entity.className,
		NodeKind:   basetypes.KindType,
		StartLine:  entity.line,
		StartCol:   0,
		PkgName:    "",
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}, em.Context)
	return &basetypes.Edge{
		From:       classID,
		To:         tableID,
		Kind:       basetypes.EdgeModelsTable,
		SourceFile: filePath,
		Line:       entity.line,
		Origin:     basetypes.OriginASTInferred,
		Meta: map[string]any{
			basetypes.MetaORM:        "doctrine",
			basetypes.MetaBinding:    "attribute",
			basetypes.MetaTableName:  entity.tableName,
			basetypes.MetaDerivation: "attribute",
		},
	}
}

// phpNodeName 返回节点 name 字段文本
func phpNodeName(n *sitter.Node, src []byte) string {
	nameNode := n.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

// phpTrimLeadingSlash 去掉 PHP 全限定名称前导反斜杠
func phpTrimLeadingSlash(name string) string {
	return strings.TrimPrefix(name, "\\")
}

// isDoctrineTableAttribute 判断属性是否为 Doctrine Table
func isDoctrineTableAttribute(name string) bool {
	return name == "Table" || name == "Doctrine\\ORM\\Mapping\\Table" || name == "ORM\\Table"
}

// phpDefinesEdge 构造文件 defines 边
func phpDefinesEdge(fromID, toID, filePath string, line int) *basetypes.Edge {
	return &basetypes.Edge{
		From:       fromID,
		To:         toID,
		Kind:       basetypes.EdgeDefines,
		SourceFile: filePath,
		Line:       line,
		Origin:     basetypes.OriginASTInferred,
	}
}

// phpResultHasNode 判断结果集中是否已存在节点
func phpResultHasNode(result *basetypes.ExtractionResult, id string) bool {
	for _, existing := range result.Nodes {
		if existing.ID == id {
			return true
		}
	}
	return false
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
