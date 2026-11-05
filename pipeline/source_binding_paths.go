package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// syntaxReturnValues preserves outer expressions and maps transparent inner values to their original slots.
func syntaxReturnValues(node *tsitter.Node, source []byte, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) ([]basetypes.SyntaxFact, []basetypes.SourceReturnSyntaxFact) {
	var facts []basetypes.SyntaxFact
	var transparent []basetypes.SourceReturnSyntaxFact
	for position, outer := range syntaxValues(node, syntax.Lists, comments) {
		value := syntaxTransparentValue(outer, syntax, comments)
		if value == nil {
			return nil, nil
		}
		facts = append(facts, operationSyntaxFact(outer, source))
		if !value.Equal(outer) {
			transparent = append(transparent, basetypes.SourceReturnSyntaxFact{Expression: operationSyntaxFact(value, source), ReturnPosition: position})
		}
	}
	return facts, transparent
}

// syntaxTransparentValue unwraps only grammar-declared wrappers with one executable child.
func syntaxTransparentValue(node *tsitter.Node, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) *tsitter.Node {
	for depth := 0; node != nil && depth < 32; depth++ {
		if containsSyntaxKind(syntax.TransparentValues, node.Type()) {
			values := syntaxValues(node, nil, comments)
			if len(values) != 1 {
				return nil
			}
			node = values[0]
			continue
		}
		if syntax.TransparentValue == nil {
			return node
		}
		value := syntax.TransparentValue(node)
		if value == nil || value.Equal(node) {
			return node
		}
		node = value
	}
	return nil
}

// syntaxNodePath follows unique direct grammar children instead of searching arbitrary descendants.
func syntaxNodePath(node *tsitter.Node, path []string) *tsitter.Node {
	for _, kind := range path {
		var selected *tsitter.Node
		for index := uint32(0); node != nil && index < node.NamedChildCount(); index++ {
			child := node.NamedChild(int(index))
			if child.Type() != kind {
				continue
			}
			if selected != nil {
				return nil
			}
			selected = child
		}
		node = selected
	}
	return node
}

// syntaxHasChildKind checks direct tokens as well as named syntax nodes.
func syntaxHasChildKind(node *tsitter.Node, kinds []string) bool {
	for index := uint32(0); index < node.ChildCount(); index++ {
		if containsSyntaxKind(kinds, node.Child(int(index)).Type()) {
			return true
		}
	}
	return false
}

// syntaxReturnAllowed rejects labelled or non-return jump forms declared by a grammar.
func syntaxReturnAllowed(node *tsitter.Node, syntax SourceBindingSyntax) bool {
	return (len(syntax.ReturnIntroducers) == 0 || syntaxHasChildKind(node, syntax.ReturnIntroducers)) && !syntaxHasChildKind(node, syntax.ReturnModifiers) && (syntax.ReturnPredicate == nil || syntax.ReturnPredicate(node))
}

// syntaxImplicitReturn admits a grammar-declared final expression directly owned by a callable body.
func syntaxImplicitReturn(node *tsitter.Node, syntax SourceBindingSyntax) bool {
	if !containsSyntaxKind(syntax.ImplicitReturnValues, node.Type()) {
		return false
	}
	if syntax.ImplicitReturnPredicate != nil {
		return syntax.ImplicitReturnPredicate(node)
	}
	block := node.Parent()
	if block != nil && syntax.ImplicitReturnField != "" && containsSyntaxKind(syntax.ImplicitReturnOwners, block.Type()) {
		body := block.ChildByFieldName(syntax.ImplicitReturnField)
		return body != nil && body.Equal(node)
	}
	if block == nil || !containsSyntaxKind(syntax.ImplicitReturnBlocks, block.Type()) || block.Parent() == nil || !containsSyntaxKind(syntax.ImplicitReturnOwners, block.Parent().Type()) {
		return false
	}
	return block.NamedChildCount() > 0 && node.Equal(block.NamedChild(int(block.NamedChildCount()-1)))
}
