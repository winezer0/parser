package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractPhpExtends extracts extends edges.
func (h *PhpHandler) extractPhpExtends(classNode *sitter.Node, src []byte, filePath string, classID string, result *basetypes.ExtractionResult) {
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
				if idx := strings.LastIndex(parentName, "\\"); idx >= 0 {
					parentName = parentName[idx+1:]
				}
				if parentName == "" {
					return
				}
				toNode := basetypes.ToNode{Name: parentName, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
				edge := basetypes.MakeEdge(classID, toNode, basetypes.EdgeExtends, filePath, int(classNode.StartPoint().Row)+1)
				result.AddEdge(edge)
				return
			}
		}
	}
}

// extractPhpImplements extracts implements edges.
func (h *PhpHandler) extractPhpImplements(classNode *sitter.Node, src []byte, filePath string, classID string, result *basetypes.ExtractionResult) {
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
				if idx := strings.LastIndex(ifaceName, "\\"); idx >= 0 {
					ifaceName = ifaceName[idx+1:]
				}
				if ifaceName == "" {
					continue
				}
				node := basetypes.ToNode{Name: ifaceName, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindInterface, IsResolved: false}
				edge := basetypes.MakeEdge(classID, node, basetypes.EdgeImplements, filePath, int(classNode.StartPoint().Row)+1)
				basetypes.SetRelationSubtype(edge, basetypes.RelationSubtypeInterfaceImpl)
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
	methodNode := &basetypes.Node{
		Kind:      basetypes.KindMethod,
		Name:      name,
		TypeName:  ownerName,
		PkgName:   em.PkgName,
		FilePath:  em.FilePath,
		StartLine: int(node.StartPoint().Row) + 1,
		EndLine:   int(node.EndPoint().Row) + 1,
		StartCol:  int(node.StartPoint().Column),
		Language:  basetypes.LanguagePHP,
		Meta:      map[string]any{basetypes.MetaReceiver: ownerName},
	}
	em.PrepareNode(methodNode)
	if !em.TryAddID(methodNode.ID) {
		return
	}
	methodNode.UpdateQualName(name, basetypes.KindMethod)
	h.emitPHPFunctionShape(node, src, methodNode)
	h.emitPHPDocCallableTypeEdges(node, src, em.FilePath, methodNode.ID, em.Result)
	em.Result.AddNode(em.PrepareNode(methodNode))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: methodNode.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: int(node.StartPoint().Row) + 1}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: methodNode.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: int(node.StartPoint().Row) + 1}))
	h.emitPHPFunctionShapeSubGraph(methodNode.ID, node, src, em, int(node.StartPoint().Row)+1)
	attrs := collectPHPAttributes(node, src)
	h.emitPHPAttributeEdges(attrs, methodNode.ID, em.FilePath, em.Result)
	h.emitPHPAttributeSemanticEdges(attrs, methodNode.ID, em.FilePath, em.Result)
}

// extractProperty extracts a property.
func (h *PhpHandler) extractProperty(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, ownerName string, ownerID string) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		pe := node.NamedChild(i)
		if pe.Type() != "property_element" {
			continue
		}
		vn := h.findChildByType(pe, "variable_name")
		if vn == nil {
			continue
		}
		nameNode := h.findChildByType(vn, "name")
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(src)
		line := int(pe.StartPoint().Row) + 1
		id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindField,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   ownerName,
			ArgCount:   nil,
			IsResolved: true,
		}, em.Context)
		if !em.TryAddID(id) {
			continue
		}
		fieldNode := &basetypes.Node{
			ID: id, Kind: basetypes.KindField, Name: name, TypeName: ownerName,
			PkgName: em.PkgName, FilePath: em.FilePath,
			StartLine: line, EndLine: line, Language: basetypes.LanguagePHP,
			Meta: map[string]any{basetypes.MetaReceiver: ownerName},
		}
		fieldNode.UpdateQualName(name, basetypes.KindField)
		em.Result.AddNode(em.PrepareNode(fieldNode))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: line}))
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: line}))
		h.emitPHPDocPropertyTypeEdge(node, src, em.FilePath, id, em.Result)
	}
}
