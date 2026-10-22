package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) walkNodeForFields(node *sitter.Node, src []byte, filePath, classID, className string, seen map[string]bool, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if node == nil {
		return
	}
	if isCppMethodFieldDeclaration(node) {
		return
	}
	if node.Type() == "field_declaration" {
		h.addFieldFromNode(node, src, filePath, classID, className, seen, result, em)
		return
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		h.walkNodeForFields(node.NamedChild(index), src, filePath, classID, className, seen, result, em)
	}
}

func (h *CppHandler) addFieldFromNode(node *sitter.Node, src []byte, filePath, classID, className string, seen map[string]bool, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if node == nil {
		return
	}
	typeName := cppNormalizeTypeName(cppDeclarationTypeName(node, src))
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		name := cppFieldDeclarationName(child, src)
		if name == "" {
			continue
		}
		id := em.ToNodeID(basetypes.ToNode{
			FilePath:   filePath,
			Name:       name,
			NodeKind:   basetypes.KindField,
			StartLine:  int(child.StartPoint().Row) + 1,
			StartCol:   basetypes.SourceColumnFromTreeSitterColumn(child.StartPoint().Column),
			TypeName:   className,
			IsResolved: true,
		})
		if seen[id] {
			continue
		}
		seen[id] = true
		meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaVisibility: cppMemberVisibility(node, src)}
		if typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
		fieldNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: id, Kind: basetypes.KindField, Name: name, TypeName: className, FilePath: filePath,
			StartLine: int(child.StartPoint().Row) + 1, EndLine: int(child.EndPoint().Row) + 1,
			Language: basetypes.LanguageCpp, Meta: meta, StartCol: 0, EndCol: 0,
		})
		result.AddNode(fieldNode)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: fieldNode.ID, To: basetypes.ToNode{ID: classID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: int(child.StartPoint().Row) + 1,
		}))
	}
}

func cppFieldDeclarationName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "field_identifier":
		return strings.TrimSpace(node.Content(src))
	case "identifier", "init_declarator", "pointer_declarator", "reference_declarator", "array_declarator", "function_declarator", "parenthesized_declarator":
		return cppExtractDeclaratorName(node, src)
	default:
		return ""
	}
}
