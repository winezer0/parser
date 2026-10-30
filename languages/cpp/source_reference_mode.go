package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

func cppAliasReferenceMode(parameter *tsitter.Node, source []byte, query basetypes.LexicalQuery) string {
	typeNode := parameter.ChildByFieldName("type")
	if query == nil || typeNode == nil || typeNode.Type() != "type_identifier" {
		return ""
	}
	position := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(typeNode.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(typeNode.StartPoint().Column)}
	name := strings.TrimSpace(typeNode.Content(source))
	visited := map[string]bool{}
	for depth := 0; depth < 8 && name != "" && !visited[name]; depth++ {
		visited[name] = true
		var selected basetypes.LexicalLookup
		if namespace, ok := query.(basetypes.LexicalNamespaceQuery); ok {
			selected = namespace.LookupNamespace(name, basetypes.LexicalNamespaceType, position)
		} else {
			selected = query.Lookup(name, position)
		}
		if selected.State != basetypes.LexicalBound || selected.Binding.Kind != basetypes.LexicalType {
			return ""
		}
		if mode := cppAliasTypeReferenceMode(selected.Binding.TypeName); mode != "" {
			return mode
		}
		name = strings.TrimSpace(selected.Binding.TypeName)
		if name == selected.Binding.Name || strings.ContainsAny(name, "*&<>()") {
			return ""
		}
	}
	return ""
}

func cppAliasTypeReferenceMode(typeName string) string {
	angleDepth := 0
	var pointer, reference, topLevelConst bool
	for _, char := range typeName {
		switch char {
		case '<':
			angleDepth++
		case '>':
			if angleDepth > 0 {
				angleDepth--
			}
		case '*':
			if angleDepth == 0 {
				pointer = true
			}
		case '&':
			if angleDepth == 0 {
				reference = true
			}
		}
		if angleDepth == 0 && strings.HasPrefix(strings.TrimSpace(typeName), "const ") {
			topLevelConst = true
		}
	}
	if reference && !pointer {
		if topLevelConst || strings.Contains(typeName, " const&") || strings.Contains(typeName, " const &") {
			return basetypes.ReferenceReadOnly
		}
		return basetypes.ReferenceReadWrite
	}
	if pointer {
		return basetypes.ReferencePointer
	}
	return ""
}

const (
	sourceReferencePointerDeclarator  = "pointer_declarator"
	sourceReferenceTypeQualifier      = "type_qualifier"
	sourceReferenceConst              = "const"
	sourceReferenceAddress            = "&"
	sourceReferenceParenthesized      = "parenthesized_declarator"
	sourceReferenceArrayDeclarator    = "array_declarator"
	sourceReferenceFunctionDeclarator = "function_declarator"
)

// sourceReferenceMode reads only the outer declarator chain, never nested function parameters.
func sourceReferenceMode(node *tsitter.Node, source []byte) string {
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
	mode := ""
	for current, depth := node.ChildByFieldName(operationDeclaratorField), 0; current != nil && depth < 16; current, depth = sourceReferenceNextDeclarator(current), depth+1 {
		switch current.Type() {
		case sourceReferencePointerDeclarator, sourceReferenceArrayDeclarator, sourceReferenceFunctionDeclarator:
			return basetypes.ReferencePointer
		case cppReferenceDeclaratorKind:
			mode = basetypes.ReferenceReadWrite
		}
	}
	if mode == basetypes.ReferenceReadWrite {
		for index := uint32(0); index < node.NamedChildCount(); index++ {
			child := node.NamedChild(int(index))
			if child.Type() == sourceReferenceTypeQualifier && child.Content(source) == sourceReferenceConst {
				return basetypes.ReferenceReadOnly
			}
		}
	}
	return mode
}

// sourceReferenceNextDeclarator unwraps declarator syntax without entering callback parameter lists.
func sourceReferenceNextDeclarator(node *tsitter.Node) *tsitter.Node {
	if child := node.ChildByFieldName(operationDeclaratorField); child != nil {
		return child
	}
	if (node.Type() == sourceReferenceParenthesized || node.Type() == cppReferenceDeclaratorKind) && node.NamedChildCount() == 1 {
		return node.NamedChild(0)
	}
	return nil
}
