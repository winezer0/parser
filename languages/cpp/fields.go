package cpp

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) walkNodeForFields(node *sitter.Node, src []byte, filePath, classID, className string, seen map[string]bool, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if node == nil {
		return
	}
	if isCppMethodFieldDeclaration(node) {
		return
	}
	if node.Type() == "field_declaration" {
		h.addFieldFromNode(node, src, filePath, classID, className, seen, result, pc)
		return
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		h.walkNodeForFields(node.NamedChild(index), src, filePath, classID, className, seen, result, pc)
	}
}

func (h *CppHandler) addFieldFromNode(node *sitter.Node, src []byte, filePath, classID, className string, seen map[string]bool, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguageCpp, result)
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
		id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   filePath,
			Name:       name,
			NodeKind:   basetypes.KindField,
			StartLine:  int(child.StartPoint().Row) + 1,
			StartCol:   int(child.StartPoint().Column),
			TypeName:   className,
			IsResolved: true,
		}, pc)
		if seen[id] {
			continue
		}
		seen[id] = true
		meta := map[string]any{basetypes.MetaReceiver: className}
		if typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
		fieldNode := &basetypes.Node{
			ID:        id,
			Kind:      basetypes.KindField,
			Name:      name,
			TypeName:  className,
			FilePath:  filePath,
			StartLine: int(child.StartPoint().Row) + 1,
			EndLine:   int(child.EndPoint().Row) + 1,
			Language:  basetypes.LanguageCpp,
			Meta:      meta,
			StartCol:  0, EndCol: 0,
		}
		basetypes.ApplyParserContextToNode(fieldNode, pc)
		result.AddNode(fieldNode)
		toNode := basetypes.ToNode{ID: classID, IsResolved: true}
		edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: int(child.StartPoint().Row) + 1})
		basetypes.ApplyParserContextToEdge(edge, pc)
		result.AddEdge(edge)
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
