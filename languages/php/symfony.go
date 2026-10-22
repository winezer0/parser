package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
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
	var index *basetypes.SyntaxFacts
	if em != nil && em.Result != nil && em.Result.FileFactIndex != nil && em.Result.FileFactIndex.SyntaxFacts() != nil {
		index = em.Result.FileFactIndex.SyntaxFacts()
	}
	h.emitSymfonyRoutesWithIndex(src, filePath, em, index)
}

// emitSymfonyRoutesWithIndex emits Symfony routes from a shared syntax index.
func (h *PhpHandler) emitSymfonyRoutesWithIndex(src []byte, filePath string, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	for _, n := range append(index.Nodes("method_declaration"), index.Nodes("function_definition")...) {
		for _, route := range phpSymfonyRoutesFromNode(n, src, em.Result.ImportBindingFacts) {
			h.emitSymfonyRoute(route, filePath, em)
		}
	}
}

// phpSymfonyRoutesFromNode extracts one route per statically known HTTP method.
func phpSymfonyRoutesFromNode(n *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) []phpSymfonyRoute {
	if n == nil || (n.Type() != "method_declaration" && n.Type() != "function_definition") {
		return nil
	}
	var routes []phpSymfonyRoute
	for _, attr := range collectPHPAttributes(n, src) {
		if !isSymfonyRouteAttribute(phpImportedAttributeName(attr.name, imports)) {
			continue
		}
		path := phpSymfonyRoutePath(attr, src)
		if path == "" {
			continue
		}
		methods := []string{"ANY"}
		if methodNode := attr.argNodes["methods"]; methodNode != nil {
			methods = phpSymfonyRouteMethods(methodNode, src)
		}
		for _, method := range methods {
			routes = append(routes, phpSymfonyRoute{
				path: path, name: attr.args["name"], methods: method,
				handler: phpNodeName(n, src), line: attr.line,
			})
		}
	}
	return routes
}

// isSymfonyRouteAttribute checks whether an attribute is a Symfony Route.
func isSymfonyRouteAttribute(name string) bool {
	rawName := phpTrimLeadingSlash(name)
	return rawName == "Route" || rawName == "Symfony\\Component\\Routing\\Annotation\\Route" || rawName == "Symfony\\Component\\Routing\\Attribute\\Route"
}

// phpSymfonyRoutePath extracts the Route path.
func phpSymfonyRoutePath(attr phpAttribute, src []byte) string {
	pathNode := attr.argNodes["path"]
	if pathNode == nil {
		pathNode = attr.argNodes["value"]
	}
	if pathNode == nil {
		pathNode = attr.argNodes[""]
	}
	if pathNode == nil || pathNode.Type() != "string" || pathNode.NamedChildCount() != 1 || pathNode.NamedChild(0).Type() != "string_content" {
		return ""
	}
	return phpExtractStringContent(pathNode, src)
}

// phpSymfonyRouteMethods reads literal method arrays without resolving dynamic expressions.
func phpSymfonyRouteMethods(node *sitter.Node, src []byte) []string {
	if node == nil || node.Type() != "array_creation_expression" {
		return nil
	}
	var methods []string
	seen := map[string]bool{}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		element := node.NamedChild(i)
		if element == nil || element.Type() != "array_element_initializer" || element.NamedChildCount() != 1 {
			return nil
		}
		value := element.NamedChild(0)
		if value == nil || value.Type() != "string" || value.NamedChildCount() != 1 || value.NamedChild(0).Type() != "string_content" {
			return nil
		}
		method := strings.ToUpper(strings.TrimSpace(phpExtractStringContent(value, src)))
		if method == "" {
			return nil
		}
		if !seen[method] {
			methods = append(methods, method)
			seen[method] = true
		}
	}
	return methods
}

// emitSymfonyRoute emits Symfony Route event nodes.
func (h *PhpHandler) emitSymfonyRoute(route phpSymfonyRoute, filePath string, em *tsemitter.NodeEmitter) {
	node := h.buildSymfonyRouteNode(route, filePath, em)
	if !phpResultHasNode(em.Result, node.ID) {
		em.Result.AddNode(node)
		em.Result.AddEdge(phpDefinesEdge(em, em.FileID, node.ID, filePath, route.line))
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
	return em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID:   em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: contractID, FilePath: filePath, StartLine: route.line, IsResolved: true}),
		Kind: basetypes.KindEvent, Name: canonical, FilePath: filePath,
		Language: basetypes.LanguagePHP, StartLine: route.line, EndLine: route.line,
		Meta: meta,
	})
}

func (h *PhpHandler) emitSymfonyDoctrineEntities(root *sitter.Node, src []byte, filePath string, em *tsemitter.NodeEmitter) {
	var index *basetypes.SyntaxFacts
	if em != nil && em.Result != nil && em.Result.FileFactIndex != nil && em.Result.FileFactIndex.SyntaxFacts() != nil {
		index = em.Result.FileFactIndex.SyntaxFacts()
	}
	h.emitSymfonyDoctrineEntitiesWithIndex(index, src, filePath, em)
}

// emitSymfonyDoctrineEntitiesWithIndex emits Doctrine entities from a shared syntax index.
func (h *PhpHandler) emitSymfonyDoctrineEntitiesWithIndex(index *basetypes.SyntaxFacts, src []byte, filePath string, em *tsemitter.NodeEmitter) {
	for _, n := range index.Nodes("class_declaration") {
		entity, ok := phpDoctrineEntityFromNode(n, src, em.Result.ImportBindingFacts)
		if ok {
			h.emitDoctrineEntity(entity, filePath, em)
		}
	}
}

// phpDoctrineEntityFromNode extracts Doctrine Entity information from a class declaration.
func phpDoctrineEntityFromNode(n *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) (phpDoctrineEntity, bool) {
	if n == nil || n.Type() != "class_declaration" {
		return phpDoctrineEntity{}, false
	}
	attrs := collectPHPAttributes(n, src)
	isEntity, tableName := phpDoctrineEntityAttrs(attrs, imports)
	if !isEntity {
		return phpDoctrineEntity{}, false
	}
	className := phpNodeName(n, src)
	if className == "" {
		return phpDoctrineEntity{}, false
	}
	tableName = phpDoctrineTableName(attrs, tableName, className, imports)
	return phpDoctrineEntity{
		className: className,
		tableName: tableName,
		node:      n,
		line:      int(n.StartPoint().Row) + 1,
		endLine:   int(n.EndPoint().Row) + 1,
	}, true
}

// phpDoctrineEntityAttrs extracts basic information from Entity/Table attributes.
func phpDoctrineEntityAttrs(attrs []phpAttribute, imports []basetypes.ImportBindingFact) (bool, string) {
	var isEntity bool
	var tableName string
	for _, attr := range attrs {
		rawName := phpImportedAttributeName(attr.name, imports)
		if rawName == "Entity" || rawName == "Doctrine\\ORM\\Mapping\\Entity" || rawName == "ORM\\Entity" {
			isEntity = true
		}
		if isDoctrineTableAttribute(rawName) {
			if t, ok := attr.args["name"]; ok && t != "" && attr.argNodes["name"] != nil && attr.argNodes["name"].Type() == "string" {
				tableName = t
			}
		}
	}
	return isEntity, tableName
}

// phpDoctrineTableName computes the Doctrine table name, preferring an explicit attribute value.
func phpDoctrineTableName(attrs []phpAttribute, tableName, className string, imports []basetypes.ImportBindingFact) string {
	if tableName == "" {
		tableName = phpDefaultTableName(className)
	}
	for _, attr := range attrs {
		rawName := phpImportedAttributeName(attr.name, imports)
		if !isDoctrineTableAttribute(rawName) {
			continue
		}
		if n := attr.args[""]; n != "" && attr.argNodes[""] != nil && attr.argNodes[""].Type() == "string" {
			tableName = n
		}
	}
	return tableName
}

// emitDoctrineEntity emits Doctrine table nodes and model mapping edges.
func (h *PhpHandler) emitDoctrineEntity(entity phpDoctrineEntity, filePath string, em *tsemitter.NodeEmitter) {
	tableID := em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindTable, Name: entity.tableName, PkgName: "orm", IsResolved: true})
	if !phpResultHasNode(em.Result, tableID) {
		em.Result.AddNode(phpDoctrineTableNode(tableID, entity, filePath, em))
	}
	em.Result.AddEdge(phpDoctrineModelsEdge(entity, tableID, filePath, em))
}

// phpDoctrineTableNode builds a Doctrine table node.
func phpDoctrineTableNode(tableID string, entity phpDoctrineEntity, filePath string, em *tsemitter.NodeEmitter) *basetypes.Node {
	return em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
		ID: tableID, Kind: basetypes.KindTable, Name: entity.tableName,
		FilePath: filePath, Language: basetypes.LanguagePHP,
		StartLine: entity.line, EndLine: entity.endLine,
		Meta: map[string]any{
			basetypes.MetaDialect: "orm",
			basetypes.MetaSchema:  "",
			basetypes.MetaSource:  "php-doctrine",
		},
	})
}

// phpDoctrineModelsEdge builds the mapping edge from a Doctrine class to its table.
func phpDoctrineModelsEdge(entity phpDoctrineEntity, tableID string, filePath string, em *tsemitter.NodeEmitter) *basetypes.Edge {
	classID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   filePath,
			Name:       entity.className,
			NodeKind:   basetypes.KindType,
			StartLine:  entity.line,
			StartCol:   0,
			PkgName:    "",
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	return em.Edge(tsemitter.EdgeSpec{
		From: classID, To: basetypes.ToNode{ID: tableID, IsResolved: true},
		Kind: basetypes.EdgeModelsTable, SourceFile: filePath, Line: entity.line,
		Origin: basetypes.OriginASTInferred, Meta: map[string]any{
			basetypes.MetaORM:        "doctrine",
			basetypes.MetaBinding:    "attribute",
			basetypes.MetaTableName:  entity.tableName,
			basetypes.MetaDerivation: "attribute",
		},
	})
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
func phpDefinesEdge(em *tsemitter.NodeEmitter, fromID, toID, filePath string, line int) *basetypes.Edge {
	return em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: basetypes.ToNode{ID: toID, IsResolved: true},
		Kind: basetypes.EdgeDefines, SourceFile: filePath, Line: line,
		Origin: basetypes.OriginASTInferred,
	})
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
