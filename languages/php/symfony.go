package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// phpSymfonyRoute stores parsed Symfony Route attribute results.
type phpSymfonyRoute struct {
	path    string
	name    string
	methods string
	handler string
	line    int
}

// phpDoctrineEntity stores parsed Doctrine Entity attribute results.
type phpDoctrineEntity struct {
	className string
	tableName string
	node      *sitter.Node
	line      int
	endLine   int
}

func (h *PhpHandler) emitSymfonyRoutes(src []byte, filePath string, em *tsemitter.NodeEmitter) {
	h.emitSymfonyRoutesWithIndex(src, filePath, em, langutils.BuildSyntaxNodeIndex(em.Root))
}

// emitSymfonyRoutesWithIndex emits Symfony routes from a shared syntax index.
func (h *PhpHandler) emitSymfonyRoutesWithIndex(src []byte, filePath string, em *tsemitter.NodeEmitter, index *langutils.SyntaxNodeIndex) {
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)
	for _, n := range append(index.Nodes("method_declaration"), index.Nodes("function_definition")...) {
		route, ok := phpSymfonyRouteFromNode(n, src)
		if ok {
			h.emitSymfonyRoute(route, filePath, funcRangeIndex, em)
		}
	}
}

// phpSymfonyRouteFromNode extracts Symfony Route information from a function or method node.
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

// phpSymfonyRouteAttrs extracts the path, name, and methods from a Route attribute.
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

// isSymfonyRouteAttribute checks whether an attribute is a Symfony Route.
func isSymfonyRouteAttribute(name string) bool {
	rawName := phpTrimLeadingSlash(name)
	return rawName == "Route" || rawName == "Symfony\\Component\\Routing\\Annotation\\Route"
}

// phpSymfonyRoutePath extracts the Route path.
func phpSymfonyRoutePath(attr phpAttribute) string {
	if p, ok := attr.args["path"]; ok && p != "" {
		return p
	}
	if p, ok := attr.args["value"]; ok && p != "" {
		return p
	}
	return phpExtractFirstAttributeValue(attr.raw)
}

// phpSymfonyRouteMethods normalizes Route HTTP methods.
func phpSymfonyRouteMethods(methods string) string {
	if methods == "" {
		return "ANY"
	}
	return methods
}

// emitSymfonyRoute emits Symfony Route event nodes and handler call edges.
func (h *PhpHandler) emitSymfonyRoute(route phpSymfonyRoute, filePath string, funcRangeIndex *basetypes.FuncRangeIndex, em *tsemitter.NodeEmitter) {
	callerID := funcRangeIndex.FindEnclosingFunc(route.line)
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

// buildSymfonyRouteNode builds a Symfony Route event node.
func (h *PhpHandler) buildSymfonyRouteNode(route phpSymfonyRoute, filePath string, em *tsemitter.NodeEmitter) *basetypes.Node {
	canonical, paramNames := graphrelations.NormalizeRoutePath(route.path)
	contractID := graphrelations.BuildContractID("http", route.methods, canonical)
	meta := map[string]any{
		basetypes.MetaEventKind:     basetypes.EventKindRoute,
		basetypes.MetaPath:          canonical,
		basetypes.MetaHTTPMethod:    route.methods,
		basetypes.MetaFramework:     basetypes.FrameworkSymfony,
		basetypes.MetaContractID:    contractID,
		basetypes.MetaRouteHandlers: []string{route.handler},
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
	return em.PrepareNode(node)
}

// phpSymfonyRouteCallEdge builds a Symfony Route handler call edge.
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

func (h *PhpHandler) emitSymfonyDoctrineEntities(root *sitter.Node, src []byte, filePath string, em *tsemitter.NodeEmitter) {
	h.emitSymfonyDoctrineEntitiesWithIndex(langutils.BuildSyntaxNodeIndex(root), src, filePath, em)
}

// emitSymfonyDoctrineEntitiesWithIndex emits Doctrine entities from a shared syntax index.
func (h *PhpHandler) emitSymfonyDoctrineEntitiesWithIndex(index *langutils.SyntaxNodeIndex, src []byte, filePath string, em *tsemitter.NodeEmitter) {
	for _, n := range index.Nodes("class_declaration") {
		entity, ok := phpDoctrineEntityFromNode(n, src)
		if ok {
			h.emitDoctrineEntity(entity, filePath, em)
		}
	}
}

// phpDoctrineEntityFromNode extracts Doctrine Entity information from a class declaration.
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

// phpDoctrineEntityAttrs extracts basic information from Entity/Table attributes.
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

// phpDoctrineTableName computes the Doctrine table name, preferring an explicit attribute value.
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

// emitDoctrineEntity emits Doctrine table nodes and model mapping edges.
func (h *PhpHandler) emitDoctrineEntity(entity phpDoctrineEntity, filePath string, em *tsemitter.NodeEmitter) {
	tableID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindTable, Name: entity.tableName, PkgName: "orm", IsResolved: true}, em.Context)
	if !phpResultHasNode(em.Result, tableID) {
		em.Result.AddNode(em.PrepareNode(phpDoctrineTableNode(tableID, entity, filePath)))
	}
	em.Result.AddEdge(em.PrepareEdge(phpDoctrineModelsEdge(entity, tableID, filePath, em)))
}

// phpDoctrineTableNode builds a Doctrine table node.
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

// phpDoctrineModelsEdge builds the mapping edge from a Doctrine class to its table.
func phpDoctrineModelsEdge(entity phpDoctrineEntity, tableID string, filePath string, em *tsemitter.NodeEmitter) *basetypes.Edge {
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

// phpNodeName returns the text of the node's name field.
func phpNodeName(n *sitter.Node, src []byte) string {
	nameNode := n.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

// phpTrimLeadingSlash removes the leading backslash from a fully qualified PHP name.
func phpTrimLeadingSlash(name string) string {
	return strings.TrimPrefix(name, "\\")
}

// isDoctrineTableAttribute checks whether an attribute is a Doctrine Table.
func isDoctrineTableAttribute(name string) bool {
	return name == "Table" || name == "Doctrine\\ORM\\Mapping\\Table" || name == "ORM\\Table"
}

// phpDefinesEdge builds a file defines edge.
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

// phpResultHasNode checks whether a node already exists in the result set.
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
