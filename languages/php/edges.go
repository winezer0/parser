package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractPhpExtends extracts extends edges.
func (h *PhpHandler) extractPhpExtends(classNode *sitter.Node, src []byte, filePath string, classID string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if classNode == nil {
		return
	}
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child == nil || child.Type() != "base_clause" {
			continue
		}
		// Look for name/qualified_name child nodes in base_clause.
		for j := 0; j < int(child.NamedChildCount()); j++ {
			sub := child.NamedChild(j)
			if sub == nil {
				continue
			}
			if sub.Type() == "name" || sub.Type() == "qualified_name" {
				parentName := strings.TrimSpace(sub.Content(src))
				if parentName == "" {
					return
				}
				canonical := (&phpExpressionContext{source: src, result: result}).typeReference(parentName, sub)
				toNode := basetypes.ToNode{Name: parentName, QualName: canonical, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
				edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeExtends, Line: int(classNode.StartPoint().Row) + 1})
				result.AddEdge(edge)
				return
			}
		}
	}
}

// extractPhpImplements extracts implements edges.
func (h *PhpHandler) extractPhpImplements(classNode *sitter.Node, src []byte, filePath string, classID string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if classNode == nil {
		return
	}
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child == nil || child.Type() != "class_interface_clause" {
			continue
		}
		for j := 0; j < int(child.NamedChildCount()); j++ {
			sub := child.NamedChild(j)
			if sub == nil {
				continue
			}
			if sub.Type() == "name" || sub.Type() == "qualified_name" {
				ifaceName := strings.TrimSpace(sub.Content(src))
				if ifaceName == "" {
					continue
				}
				canonical := (&phpExpressionContext{source: src, result: result}).typeReference(ifaceName, sub)
				node := basetypes.ToNode{Name: ifaceName, QualName: canonical, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindInterface, IsResolved: false}
				edge := em.Edge(tsemitter.EdgeSpec{
					From: classID, To: node, Kind: basetypes.EdgeImplements, Line: int(classNode.StartPoint().Row) + 1,
					Meta: basetypes.RelationSubtypeMeta(basetypes.RelationSubtypeInterfaceImpl),
				})
				result.AddEdge(edge)
			}
		}
	}
}

// extractPhpMembers extracts class members and returns a map from method name to AST node.
func (h *PhpHandler) extractPhpMembers(body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, ownerName string, ownerID string) map[string]*sitter.Node {
	methodNodes := make(map[string]*sitter.Node)
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		switch child.Type() {
		case "method_declaration":
			if n := child.ChildByFieldName("name"); n != nil {
				methodNodes[n.Content(src)] = child
			}
			h.extractMethod(child, src, em, ownerName, ownerID)
		case "property_declaration":
			h.extractProperty(child, src, em, ownerName, ownerID)
		}
	}
	return methodNodes
}

// extractMethod extracts a method.
func (h *PhpHandler) extractMethod(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, ownerName string, ownerID string) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	methodNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindMethod, Name: name, TypeName: ownerName, PkgName: em.PkgName,
		FilePath: em.FilePath, StartLine: int(node.StartPoint().Row) + 1,
		EndLine: int(node.EndPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column),
		EndCol:   basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column),
		Language: basetypes.LanguagePHP, Meta: phpMethodMeta(node, src, ownerName, name),
	})
	if !em.TryAddID(methodNode.ID) {
		return
	}
	h.emitPHPFunctionShape(node, src, methodNode)
	em.Result.AddNode(methodNode)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: methodNode.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: int(node.StartPoint().Row) + 1}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: methodNode.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: int(node.StartPoint().Row) + 1}))
	h.emitPHPFunctionShapeSubGraph(methodNode.ID, node, src, em, int(node.StartPoint().Row)+1)
	h.emitPHPDocCallableTypeEdges(node, src, methodNode.ID, em)
	if name == "__construct" {
		h.extractPromotedProperties(node, src, em, ownerName, ownerID)
	}
	attrs := collectPHPAttributes(node, src)
	h.emitPHPAttributeEdges(attrs, methodNode.ID, em.FilePath, em.Result, em)
	h.emitPHPAttributeSemanticEdges(attrs, methodNode.ID, em.FilePath, em.Result, em)
}

func phpMethodMeta(node *sitter.Node, src []byte, ownerName, name string) map[string]any {
	meta := map[string]any{
		basetypes.MetaReceiverBinding: basetypes.CallReceiverNone,
		basetypes.MetaReceiver:        ownerName,
		basetypes.MetaVisibility:      basetypes.VisibilityPublic,
	}
	if visibility := phpVisibility(node, src); visibility != "" {
		meta[basetypes.MetaVisibility] = visibility
	}
	header := node.Content(src)
	if index := strings.Index(header, "function"); index >= 0 {
		header = header[:index]
	}
	for _, token := range strings.Fields(header) {
		if token == "static" {
			meta[basetypes.MetaIsStatic] = true
			break
		}
	}
	if name == "__construct" {
		meta[basetypes.MetaIsConstructor] = true
	}
	return meta
}

// extractProperty extracts a property.
func (h *PhpHandler) extractProperty(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, ownerName string, ownerID string) {
	rawType, typePriority := phpPropertyType(node, src)
	fieldType := phpNormalizeClassName(rawType)
	var container *sitter.Node
	if parent := node.Parent(); parent != nil {
		container = parent.Parent()
	}
	propertyScope := phpBuildPropertyScope(container, src, &phpExpressionContext{source: src, result: em.Result})
	for i := 0; i < int(node.NamedChildCount()); i++ {
		pe := node.NamedChild(i)
		if pe == nil || pe.Type() != "property_element" {
			continue
		}
		meta := map[string]any{basetypes.MetaReceiver: ownerName}
		if visibility := phpVisibility(node, src); visibility != "" {
			meta[basetypes.MetaVisibility] = visibility
		}
		propertyType, propertyPriority := fieldType, typePriority
		if propertyType == "" && rawType == "" {
			propertyType, propertyPriority = propertyScope.lookup(phpPropertyElementName(pe, src))
		}
		h.emitPHPProperty(phpPropertyEmission{
			node: pe, src: src, em: em, ownerName: ownerName, ownerID: ownerID,
			fieldType: propertyType, typePriority: propertyPriority, meta: meta,
		})
	}
}

// extractPromotedProperties emits fields declared through constructor promotion.
func (h *PhpHandler) extractPromotedProperties(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, ownerName, ownerID string) {
	params := node.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil || param.Type() != "property_promotion_parameter" {
			continue
		}
		typeName := ""
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			typeName = phpNormalizeClassName(typeNode.Content(src))
		}
		meta := map[string]any{
			basetypes.MetaReceiver:           ownerName,
			basetypes.MetaIsConstructorParam: true,
		}
		if visibility := phpVisibility(param, src); visibility != "" {
			meta[basetypes.MetaVisibility] = visibility
		}
		h.emitPHPProperty(phpPropertyEmission{
			node: param, src: src, em: em, ownerName: ownerName, ownerID: ownerID,
			fieldType: typeName, typePriority: phpPropertyTypeDeclared, meta: meta,
		})
	}
}

type phpPropertyEmission struct {
	node         *sitter.Node
	src          []byte
	em           *tsemitter.NodeEmitter
	ownerName    string
	ownerID      string
	fieldType    string
	typePriority int
	meta         map[string]any
}

// emitPHPProperty emits a PHP field node and its structural and type edges.
func (h *PhpHandler) emitPHPProperty(input phpPropertyEmission) {
	name := phpPropertyNodeName(input.node, input.src)
	if name == "" {
		return
	}
	line := int(input.node.StartPoint().Row) + 1
	id :=

		input.em.ToNodeID(basetypes.ToNode{
			FilePath:   input.em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindField,
			StartLine:  line,
			StartCol:   basetypes.SourceColumnFromTreeSitterColumn(input.node.StartPoint().Column),
			PkgName:    input.em.PkgName,
			TypeName:   input.ownerName,
			ArgCount:   nil,
			IsResolved: true,
		})

	if !input.em.TryAddID(id) {
		return
	}
	if input.meta == nil {
		input.meta = map[string]any{}
	}
	if input.fieldType != "" {
		input.meta[basetypes.MetaFieldType] = input.fieldType
	}
	fieldNode := input.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindField, Name: name, TypeName: input.ownerName,
		StartLine: line, EndLine: int(input.node.EndPoint().Row) + 1,
		StartCol: basetypes.SourceColumnFromTreeSitterColumn(input.node.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(input.node.EndPoint().Column),
		Language: basetypes.LanguagePHP, Meta: input.meta,
	})
	input.em.Result.AddNode(fieldNode)
	input.em.Result.AddEdge(input.em.Edge(tsemitter.EdgeSpec{From: input.em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: line}))
	input.em.Result.AddEdge(input.em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: input.ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: line}))
	phpEmitPropertyTypeEdge(id, input.fieldType, input.typePriority, line, input.em)
}

// phpEmitPropertyTypeEdge emits the declared or documented property type fact.
func phpEmitPropertyTypeEdge(fieldID, fieldType string, typePriority, line int, em *tsemitter.NodeEmitter) {
	if fieldID == "" || strings.TrimSpace(fieldType) == "" || em == nil {
		return
	}
	origin := basetypes.OriginASTInferred
	level := basetypes.TypeEvidenceAnnotated
	source := basetypes.TypeEvidenceSourceDocAnnotation
	if typePriority == phpPropertyTypeDeclared {
		origin = basetypes.OriginASTResolved
		level = basetypes.TypeEvidenceDeclared
		source = basetypes.TypeEvidenceSourceASTAnnotation
	}
	ref := phpDeclaredTypeRef(fieldType, level, source)
	declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
		From: fieldID, Kind: basetypes.EdgeTypedAs,
		Ref: ref, Line: line, Origin: origin,
	})
	emitPHPCompositeTypeReferences(fieldID, ref, em, line)
}

// phpPropertyNodeName extracts a static field name from a property or promoted parameter node.
func phpPropertyNodeName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	if nameNode.Type() == "by_ref" {
		nameNode = phpFindNamedChild(nameNode, "variable_name")
	}
	if nameNode == nil || nameNode.Type() != "variable_name" {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(nameNode.Content(src)), "$")
}

// phpVisibility returns the canonical visibility declared on a PHP node.
func phpVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	visibility := node.ChildByFieldName("visibility")
	if visibility == nil {
		visibility = phpFindNamedChild(node, "visibility_modifier")
	}
	if visibility == nil {
		return ""
	}
	switch strings.TrimSpace(visibility.Content(src)) {
	case basetypes.VisibilityPublic:
		return basetypes.VisibilityPublic
	case basetypes.VisibilityPrivate:
		return basetypes.VisibilityPrivate
	case basetypes.VisibilityProtected:
		return basetypes.VisibilityProtected
	default:
		return ""
	}
}
