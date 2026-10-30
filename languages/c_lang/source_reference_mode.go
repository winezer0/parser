package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

func cAliasReferenceMode(parameter *tsitter.Node, source []byte, query basetypes.LexicalQuery) string {
	typeNode := parameter.ChildByFieldName("type")
	if query == nil || typeNode == nil || typeNode.Type() != "type_identifier" {
		return ""
	}
	position := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(typeNode.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(typeNode.StartPoint().Column)}
	selected := query.Lookup(strings.TrimSpace(typeNode.Content(source)), position)
	if selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalType {
		// C lexical facts retain the alias base type but not pointer declarator shape.
		return basetypes.ReferenceUnknown
	}
	return ""
}

const (
	sourceReferencePointerDeclarator  = "pointer_declarator"
	sourceReferenceParenthesized      = "parenthesized_declarator"
	sourceReferenceAddress            = "&"
	sourceReferenceArrayDeclarator    = "array_declarator"
	sourceReferenceFunctionDeclarator = "function_declarator"
)

// sourceReferenceMode reads only the outer declarator chain, never nested function parameters.
func sourceReferenceMode(node *tsitter.Node, _ []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == sourceAccessPointerExpression {
		for index := uint32(0); index < node.ChildCount(); index++ {
			if node.Child(int(index)).Type() == sourceReferenceAddress {
				return basetypes.ReferencePointer
			}
		}
		return ""
	}
	for current, depth := node.ChildByFieldName(operationDeclaratorField), 0; current != nil && depth < 16; current, depth = sourceReferenceNextDeclarator(current), depth+1 {
		if current.Type() == sourceReferencePointerDeclarator || current.Type() == sourceReferenceArrayDeclarator || current.Type() == sourceReferenceFunctionDeclarator {
			return basetypes.ReferencePointer
		}
	}
	return ""
}

// sourceReferenceNextDeclarator unwraps only a unique parenthesized declarator, never its parameter lists.
func sourceReferenceNextDeclarator(node *tsitter.Node) *tsitter.Node {
	if child := node.ChildByFieldName(operationDeclaratorField); child != nil {
		return child
	}
	if node.Type() == sourceReferenceParenthesized && node.NamedChildCount() == 1 {
		return node.NamedChild(0)
	}
	return nil
}
