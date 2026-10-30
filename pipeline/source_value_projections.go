package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

type sourceProjectionLeaf struct {
	Node *tsitter.Node
	Path []int
}

type sourceProjectionInput struct {
	Call, Target *tsitter.Node
	Position     int
}

// projectedReturnBindings keeps container element paths separate from callable return positions.
func projectedReturnBindings(operation *tsitter.Node, source []byte, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) []basetypes.SourceProjectedReturnSyntaxFact {
	var result []basetypes.SourceProjectedReturnSyntaxFact
	for position, value := range syntaxValues(operation, syntax.Lists, comments) {
		result = append(result, projectedValueBindings(value, source, syntax, comments, position)...)
	}
	return result
}

// projectedValueBindings records only complete, fixed literal sequence projections.
func projectedValueBindings(value *tsitter.Node, source []byte, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact, position int) []basetypes.SourceProjectedReturnSyntaxFact {
	value = syntaxTransparentValue(value, syntax, comments)
	if syntax.Projections == nil || value == nil || !containsSyntaxKind(syntax.Projections.Values, value.Type()) {
		return nil
	}
	leaves, ok := projectionLeaves(value, syntax, comments, false, nil)
	if !ok {
		return nil
	}
	var result []basetypes.SourceProjectedReturnSyntaxFact
	for _, leaf := range leaves {
		result = append(result, basetypes.SourceProjectedReturnSyntaxFact{Expression: operationSyntaxFact(leaf.Node, source), ReturnPosition: position, ValuePath: leaf.Path})
	}
	return result
}

// projectedResultBindings retains real destructured receiving occurrences instead of flattening return slots.
func projectedResultBindings(input sourceProjectionInput, source []byte, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) []basetypes.SourceResultSyntaxFact {
	if syntax.Projections == nil || !containsSyntaxKind(syntax.Projections.Targets, input.Target.Type()) {
		return nil
	}
	leaves, ok := projectionLeaves(input.Target, syntax, comments, true, nil)
	if !ok {
		return nil
	}
	var result []basetypes.SourceResultSyntaxFact
	for _, leaf := range leaves {
		result = append(result, basetypes.SourceResultSyntaxFact{Call: operationSyntaxFact(input.Call, source), Target: operationSyntaxFact(leaf.Node, source), TargetKind: sourceResultTargetKind(leaf.Node, syntax), ReturnPosition: input.Position, ValuePath: leaf.Path, Ignored: containsSyntaxKind(syntax.IgnoredTargets, leaf.Node.Content(source))})
	}
	return result
}

// projectionLeaves rejects incomplete collections, defaults and rest patterns as a whole.
func projectionLeaves(node *tsitter.Node, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact, target bool, path []int) ([]sourceProjectionLeaf, bool) {
	if node == nil || len(path) > 8 {
		return nil, false
	}
	if !target {
		node = syntaxTransparentValue(node, syntax, comments)
		if node == nil {
			return nil, false
		}
	}
	shape := syntax.Projections
	if syntaxHasChildKind(node, shape.Excluded) {
		return nil, false
	}
	if containsSyntaxKind(shape.ElementWrappers, node.Type()) {
		values := syntaxValues(node, nil, comments)
		if len(values) != 1 {
			return nil, false
		}
		node = values[0]
	}
	kinds := shape.Values
	if target {
		kinds = shape.Targets
	}
	if containsSyntaxKind(shape.Excluded, node.Type()) {
		return nil, false
	}
	if !containsSyntaxKind(kinds, node.Type()) {
		return []sourceProjectionLeaf{{Node: node, Path: append([]int(nil), path...)}}, !target || containsSyntaxKind(shape.Leaves, node.Type())
	}
	if !sequenceSlotsComplete(node, shape.Separator, comments) {
		return nil, false
	}
	var result []sourceProjectionLeaf
	for index, value := range syntaxValues(node, nil, comments) {
		if index >= 64 {
			return nil, false
		}
		next := append(append([]int(nil), path...), index)
		leaves, ok := projectionLeaves(value, syntax, comments, target, next)
		if !ok || len(result)+len(leaves) > 64 {
			return nil, false
		}
		result = append(result, leaves...)
	}
	return result, true
}
