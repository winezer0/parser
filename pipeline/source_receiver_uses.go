package pipeline

import (
	"slices"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// collectReceiverUse retains actual receiver syntax only in an authoritative instance callable.
func collectReceiverUse(node *tsitter.Node, source []byte, syntax SourceBindingSyntax, operation *basetypes.SourceOperationFact) {
	shape := syntax.Receiver
	if shape == nil || !containsSyntaxKind(shape.Kinds, node.Type()) || shape.Text != "" && node.Content(source) != shape.Text || !instanceReceiverOwner(node, source, shape) {
		return
	}
	fact := operationSyntaxFact(node, source)
	for _, expression := range operation.Expressions {
		if expression.StartByte == fact.StartByte && expression.EndByte == fact.EndByte {
			fact = expression
			break
		}
	}
	if !slices.Contains(operation.Expressions, fact) {
		operation.Expressions = append(operation.Expressions, fact)
	}
	if !slices.Contains(operation.ReceiverUses, fact) {
		operation.ReceiverUses = append(operation.ReceiverUses, fact)
	}
}

// instanceReceiverOwner stops at lexical barriers instead of borrowing an outer method's receiver.
func instanceReceiverOwner(node *tsitter.Node, source []byte, shape *SourceReceiverSyntax) bool {
	if parent := node.Parent(); parent != nil && containsSyntaxKind(shape.QualifiedParents, parent.Type()) {
		object := parent.ChildByFieldName(shape.ObjectField)
		if object == nil || !object.Equal(node) {
			return false
		}
	}
	for owner := node.Parent(); owner != nil; owner = owner.Parent() {
		if containsSyntaxKind(shape.Owners, owner.Type()) {
			return !receiverOwnerStatic(owner, source, shape) && (owner.Parent() != nil && containsSyntaxKind(shape.OwnerParents, owner.Parent().Type()) || shape.ReceiverField != "" && owner.ChildByFieldName(shape.ReceiverField) != nil)
		}
		if containsSyntaxKind(shape.Barriers, owner.Type()) {
			return false
		}
	}
	return false
}

// receiverOwnerStatic reads only grammar-owned declaration modifiers.
func receiverOwnerStatic(owner *tsitter.Node, source []byte, shape *SourceReceiverSyntax) bool {
	for index := uint32(0); index < owner.ChildCount(); index++ {
		child := owner.Child(int(index))
		if containsSyntaxKind(shape.StaticModifiers, child.Type()) && (child.Content(source) == shape.StaticToken || syntaxHasChildKind(child, []string{shape.StaticToken})) {
			return true
		}
	}
	return false
}

// receiverArgumentToken preserves grammars whose receiver keyword is an unnamed argument token.
func receiverArgumentToken(argument *tsitter.Node, syntax SourceBindingSyntax) *tsitter.Node {
	if syntax.Receiver == nil || argument.ChildCount() != 1 {
		return nil
	}
	child := argument.Child(0)
	if containsSyntaxKind(syntax.Receiver.Kinds, child.Type()) {
		return child
	}
	return nil
}
