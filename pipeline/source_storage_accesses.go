package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

func sourceResultTargetKind(node *tsitter.Node, syntax SourceBindingSyntax) string {
	node = sourceTransparentAccessBase(node, syntax)
	if node == nil {
		return basetypes.SourceTargetUnknown
	}
	for _, shape := range syntax.Accesses {
		if node.Type() == shape.Kind {
			base, selector := sourceAccessParts(node, shape)
			if base != nil && (shape.AccessKind == basetypes.SourceAccessDereference || selector != nil) {
				return basetypes.SourceTargetStorage
			}
		}
	}
	if containsSyntaxKind(sourceDirectTargetKinds(syntax), node.Type()) {
		return basetypes.SourceTargetDirectValue
	}
	return basetypes.SourceTargetUnknown
}

func sourceDirectTargetKinds(syntax SourceBindingSyntax) []string {
	directTargets := append([]string(nil), syntax.DirectTargets...)
	if syntax.Projections == nil {
		return directTargets
	}
	for _, kind := range syntax.Projections.Leaves {
		isAccess := false
		for _, shape := range syntax.Accesses {
			if kind == shape.Kind {
				isAccess = true
				break
			}
		}
		if !isAccess {
			directTargets = append(directTargets, kind)
		}
	}
	return directTargets
}

// sourceAccessFacts records grammar-owned base and selector occurrences without resolving aliases.
func sourceAccessFacts(node *tsitter.Node, source []byte, syntax SourceBindingSyntax) []basetypes.SourceAccessSyntaxFact {
	var result []basetypes.SourceAccessSyntaxFact
	for _, shape := range syntax.Accesses {
		if node.Type() != shape.Kind || shape.RequiredToken != "" && !syntaxHasChildKind(node, []string{shape.RequiredToken}) {
			continue
		}
		base, selector := sourceAccessParts(node, shape)
		if base == nil {
			continue
		}
		selector = sourceAccessSelector(selector, shape.SelectorWrappers)
		fact := basetypes.SourceAccessSyntaxFact{Expression: operationSyntaxFact(node, source), Base: operationSyntaxFact(base, source), Kind: shape.AccessKind, BaseStable: sourceStableStorageBase(base, syntax, source)}
		if selector != nil {
			fact.Selector = operationSyntaxFact(selector, source)
			fact.StaticSelector = node.NamedChildCount() == 2 && containsSyntaxKind(shape.StaticSelectors, selector.Type())
		}
		result = append(result, fact)
	}
	return result
}

func sourceAccessParts(node *tsitter.Node, shape SourceAccessSyntax) (*tsitter.Node, *tsitter.Node) {
	base := node.ChildByFieldName(shape.BaseField)
	if base == nil && shape.BaseFirst && node.NamedChildCount() > 0 {
		base = node.NamedChild(0)
	}
	selector := node.ChildByFieldName(shape.SelectorField)
	if selector == nil && shape.SelectorLast && node.NamedChildCount() > 1 {
		selector = node.NamedChild(int(node.NamedChildCount() - 1))
	}
	return base, selector
}

func sourceStableStorageBase(node *tsitter.Node, syntax SourceBindingSyntax, source []byte) bool {
	node = sourceTransparentAccessBase(node, syntax)
	if node == nil {
		return false
	}
	if containsSyntaxKind(sourceDirectTargetKinds(syntax), node.Type()) || node.NamedChildCount() == 0 && (node.Content(source) == "this" || node.Content(source) == "self" || node.Content(source) == "$this") {
		return true
	}
	for _, shape := range syntax.Accesses {
		if node.Type() != shape.Kind || shape.AccessKind == basetypes.SourceAccessDereference {
			continue
		}
		base, selector := sourceAccessParts(node, shape)
		selector = sourceAccessSelector(selector, shape.SelectorWrappers)
		if base != nil && selector != nil && node.NamedChildCount() == 2 && containsSyntaxKind(shape.StaticSelectors, selector.Type()) && sourceStableStorageBase(base, syntax, source) {
			return true
		}
	}
	return false
}

func sourceTransparentAccessBase(node *tsitter.Node, syntax SourceBindingSyntax) *tsitter.Node {
	for node != nil {
		var inner *tsitter.Node
		if syntax.TransparentValue != nil {
			inner = syntax.TransparentValue(node)
		} else if containsSyntaxKind(syntax.TransparentValues, node.Type()) && node.NamedChildCount() == 1 {
			inner = node.NamedChild(0)
		}
		if inner == nil || inner.Equal(node) {
			return node
		}
		node = inner
	}
	return nil
}

// sourceAccessSelector unwraps only one-child selector grammar, never a dynamic expression or argument list.
func sourceAccessSelector(node *tsitter.Node, wrappers []string) *tsitter.Node {
	for node != nil && containsSyntaxKind(wrappers, node.Type()) && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	return node
}

// markWrittenAccesses marks only an actual receiving expression, not reads of its nested base.
func markWrittenAccesses(node *tsitter.Node, syntax SourceBindingSyntax, operation *basetypes.SourceOperationFact, comments []basetypes.SyntaxFact) {
	left, _ := assignmentSyntaxValues(node, syntax, comments)
	left = storageAssignmentTargets(left, syntax, comments)
	for index := range operation.Accesses {
		for _, target := range left {
			if operation.Accesses[index].Expression.StartByte == target.StartByte() && operation.Accesses[index].Expression.EndByte == target.EndByte() {
				operation.Accesses[index].Written = true
			}
		}
	}
}

// storageAssignmentTargets expands only complete grammar-declared destructuring targets.
func storageAssignmentTargets(targets []*tsitter.Node, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) []*tsitter.Node {
	result := append([]*tsitter.Node(nil), targets...)
	if syntax.Projections == nil {
		return result
	}
	for _, target := range targets {
		if !containsSyntaxKind(syntax.Projections.Targets, target.Type()) {
			continue
		}
		leaves, ok := projectionLeaves(target, syntax, comments, true, nil)
		if !ok {
			continue
		}
		for _, leaf := range leaves {
			result = append(result, leaf.Node)
		}
	}
	return result
}
