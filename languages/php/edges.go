package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractPhpExtends 提取继承边
func (h *PhpHandler) extractPhpExtends(classNode *sitter.Node, src []byte, filePath string, classID basetypes.NodeString, result *basetypes.ExtractionResult) {
	if classNode == nil {
		return
	}
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child == nil || child.Type() != "base_clause" {
			continue
		}
		// 在 base_clause 中查找 name/qualified_name 子节点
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
				result.Edges = append(result.Edges, basetypes.MakeEdge(classID, langutils.BuildSymbolToNode(parentName, basetypes.LanguagePHP, basetypes.KindType), basetypes.EdgeExtends, filePath, int(classNode.StartPoint().Row)+1))
				return
			}
		}
	}
}

// extractPhpImplements 提取实现边
func (h *PhpHandler) extractPhpImplements(classNode *sitter.Node, src []byte, filePath string, classID basetypes.NodeString, result *basetypes.ExtractionResult) {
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
				result.Edges = append(result.Edges, basetypes.MakeEdge(classID, langutils.BuildSymbolToNode(ifaceName, basetypes.LanguagePHP, basetypes.KindInterface), basetypes.EdgeImplements, filePath, int(classNode.StartPoint().Row)+1))
			}
		}
	}
}

// extractPhpMembers 提取类成员，返回方法名到 AST 节点的映射
func (h *PhpHandler) extractPhpMembers(body *sitter.Node, src []byte, em *basetypes.NodeEmitter, ownerName string, ownerID basetypes.NodeString) map[string]*sitter.Node {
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

// extractMethod 提取方法
func (h *PhpHandler) extractMethod(node *sitter.Node, src []byte, em *basetypes.NodeEmitter, ownerName string, ownerID basetypes.NodeString) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	id := basetypes.BuildNodeID(em.FilePath, int(node.StartPoint().Row)+1, 0, basetypes.KindMethod, name)
	if !em.TryAddID(id) {
		return
	}
	methodNode := &basetypes.Node{ID: id, Kind: basetypes.KindMethod, Name: name, FilePath: em.FilePath, StartLine: int(node.StartPoint().Row) + 1, EndLine: int(node.EndPoint().Row) + 1, Language: basetypes.LanguagePHP, Meta: map[string]any{basetypes.MetaReceiver: ownerName}}
	emitPHPFunctionShape(node, src, methodNode)
	emitPHPDocCallableTypeEdges(node, src, em.FilePath, id, em.Result)
	em.Result.Nodes = append(em.Result.Nodes, methodNode)
	em.AddDefinesEdge(id, int(node.StartPoint().Row)+1)
	em.AddMemberOfEdge(id, ownerID, int(node.StartPoint().Row)+1)
	emitPHPFunctionShapeSubGraph(string(id), node, src, em.FilePath, int(node.StartPoint().Row)+1, em.Result)
	attrs := collectPHPAttributes(node, src)
	emitPHPAttributeEdges(attrs, id, em.FilePath, em.Result)
	emitPHPAttributeSemanticEdges(attrs, id, em.FilePath, em.Result)
}

// extractProperty 提取属性
func (h *PhpHandler) extractProperty(node *sitter.Node, src []byte, em *basetypes.NodeEmitter, ownerName string, ownerID basetypes.NodeString) {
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
		id := basetypes.BuildNodeID(em.FilePath, line, 0, basetypes.KindField, name)
		if !em.TryAddID(id) {
			continue
		}
		em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{ID: id, Kind: basetypes.KindField, Name: name, FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguagePHP, Meta: map[string]any{basetypes.MetaReceiver: ownerName}})
		em.AddDefinesEdge(id, line)
		em.AddMemberOfEdge(id, ownerID, line)
		emitPHPDocPropertyTypeEdge(node, src, em.FilePath, id, em.Result)
	}
}
