package cpp

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkNodeForFields visits field declarations owned by one class.
func (h *CppHandler) walkNodeForFields(node *sitter.Node, projection *cppClassProjection) {
	if node == nil {
		return
	}
	if isCppMethodFieldDeclaration(node) {
		return
	}
	if node.Type() == "field_declaration" {
		h.addFieldFromNode(node, projection)
		return
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		h.walkNodeForFields(node.NamedChild(index), projection)
	}
}

// addFieldFromNode emits fields using their declaration tokens.
func (h *CppHandler) addFieldFromNode(node *sitter.Node, projection *cppClassProjection) {
	src, em := projection.source, projection.em
	filePath, className, classID, seen, result := em.FilePath, projection.name, projection.id, em.Seen, em.Result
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
		token := cpplexical.DeclaratorIdentifier(child)
		if token == nil {
			continue
		}
		at := cpplexical.Position(token)
		id := em.ToNodeID(basetypes.ToNode{
			FilePath:   filePath,
			Name:       name,
			NodeKind:   basetypes.KindField,
			StartLine:  at.Line,
			StartCol:   at.Column,
			TypeName:   className,
			QualName:   className + "::" + name,
			IsResolved: true,
		})
		if seen[id] {
			continue
		}
		seen[id] = true
		meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaVisibility: cppMemberVisibility(node, src), basetypes.MetaLexicalDeclaration: fmt.Sprintf("%d:%d", at.Line, at.Column)}
		if typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
		fieldNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: id, Kind: basetypes.KindField, Name: name, TypeName: className, QualName: className + "::" + name, FilePath: filePath,
			StartLine: at.Line, EndLine: int(child.EndPoint().Row) + 1,
			Language: basetypes.LanguageCpp, Meta: meta, StartCol: at.Column, EndCol: basetypes.SourceColumnFromTreeSitterColumn(child.EndPoint().Column),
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
