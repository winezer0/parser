package java

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractJavaImplements extracts implements edges
func (h *JavaHandler) extractJavaImplements(classNode *sitter.Node, src []byte, filePath, classID string, importsByName map[string]string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if classNode == nil {
		return
	}
	interfaces := classNode.ChildByFieldName("interfaces")
	if interfaces == nil {
		return
	}
	// Look for type_list child node
	var typeList *sitter.Node
	for i := 0; i < int(interfaces.NamedChildCount()); i++ {
		child := interfaces.NamedChild(i)
		if child != nil && child.Type() == "type_list" {
			typeList = child
			break
		}
	}
	if typeList == nil {
		h.extractJavaImplementsFromChildren(interfaces, src, filePath, classID, importsByName, result, em)
		return
	}
	h.extractJavaImplementsFromTypeList(typeList, src, filePath, classID, importsByName, result, em)
}

// extractJavaImplementsFromChildren extracts implements edges from children of interfaces
func (h *JavaHandler) extractJavaImplementsFromChildren(interfaces *sitter.Node, src []byte, filePath, classID string, importsByName map[string]string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	for i := 0; i < int(interfaces.NamedChildCount()); i++ {
		child := interfaces.NamedChild(i)
		if child == nil {
			continue
		}
		ifaceName := extractJavaInterfaceName(child, src)
		if ifaceName == "" {
			continue
		}
		h.emitJavaImplementsEdge(child, ifaceName, filePath, classID, importsByName, result, em)
	}
}

// extractJavaImplementsFromTypeList extracts implements edges from type_list nodes
func (h *JavaHandler) extractJavaImplementsFromTypeList(typeList *sitter.Node, src []byte, filePath, classID string, importsByName map[string]string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	for i := 0; i < int(typeList.NamedChildCount()); i++ {
		child := typeList.NamedChild(i)
		if child == nil {
			continue
		}
		ifaceName := extractJavaInterfaceName(child, src)
		if ifaceName == "" {
			continue
		}
		h.emitJavaImplementsEdge(child, ifaceName, filePath, classID, importsByName, result, em)
	}
}

// extractJavaInterfaceName extracts interface name from type node
func extractJavaInterfaceName(node *sitter.Node, src []byte) string {
	switch node.Type() {
	case "type_identifier":
		return node.Content(src)
	case "generic_type":
		if node.NamedChildCount() > 0 {
			return node.NamedChild(0).Content(src)
		}
	case "scoped_type_identifier":
		text := node.Content(src)
		if idx := strings.LastIndex(text, "."); idx > 0 {
			return text[idx+1:]
		}
		return text
	}
	return ""
}

// emitJavaImplementsEdge emits implements edge
func (h *JavaHandler) emitJavaImplementsEdge(node *sitter.Node, ifaceName, filePath, classID string, importsByName map[string]string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	// Build implements edge using ToNode
	var toNode basetypes.ToNode
	if imp, ok := importsByName[ifaceName]; ok && imp != "" {
		classification := basetypes.ImportTargetClassification(basetypes.ModuleUnknown)
		// Keep the semantic endpoint kind even when the target is imported.
		// PkgName retains the unresolved package identity for later resolution.
		toNode = basetypes.ToNode{NodeKind: basetypes.KindInterface, PkgName: imp, Name: ifaceName, Language: basetypes.LanguageJava, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{
			From: classID, To: toNode, Kind: basetypes.EdgeImplements, Line: int(node.StartPoint().Row) + 1,
			Meta: basetypes.RelationSubtypeMeta(basetypes.RelationSubtypeInterfaceImpl), Classification: classification})

		result.AddEdge(edge)
		return
	} else {
		toNode = basetypes.ToNode{NodeKind: basetypes.KindType, Name: ifaceName, Language: basetypes.LanguageJava, IsResolved: false}
	}
	edge := em.Edge(tsemitter.EdgeSpec{
		From: classID, To: toNode, Kind: basetypes.EdgeImplements, Line: int(node.StartPoint().Row) + 1,

		Meta: basetypes.RelationSubtypeMeta(basetypes.RelationSubtypeInterfaceImpl), Classification: basetypes.TargetClassification{

			// isJavaNodeDefined checks if a node is already defined
			State: basetypes.ResolutionUnresolved},
	})
	result.AddEdge(edge)
}

func isJavaNodeDefined(result *basetypes.ExtractionResult, nodeID string) bool {
	for _, n := range result.Nodes {
		if n.ID == nodeID {
			return true
		}
	}
	return false
}
