package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// operationBindings projects only explicit grammar relationships, never inferred value flow.
func operationBindings(operation *tsitter.Node, source []byte, syntax SourceBindingSyntax, fact *basetypes.SourceOperationFact, comments []basetypes.SyntaxFact) {
	if len(syntax.Calls) == 0 {
		return
	}
	for _, gap := range syntax.BindingGaps {
		if operation.Type() == gap.OperationKind {
			targetRoot := syntaxNodePath(operation, gap.Path)
			if targetRoot == nil {
				continue
			}
			targets := []*tsitter.Node(nil)
			if gap.TargetNodes != nil {
				targets = gap.TargetNodes(targetRoot)
			} else if len(gap.TargetKinds) != 0 {
				var collectTargets func(*tsitter.Node)
				collectTargets = func(target *tsitter.Node) {
					if containsSyntaxKind(gap.TargetKinds, target.Type()) {
						targets = append(targets, target)
					}
					for index := uint32(0); index < target.ChildCount(); index++ {
						collectTargets(target.Child(int(index)))
					}
				}
				collectTargets(targetRoot)
			}
			if gap.RequireTarget && len(targets) == 0 {
				continue
			}
			fact.BindingGaps = append(fact.BindingGaps, gap.Reason)
			for _, target := range targets {
				fact.BindingGapFacts = append(fact.BindingGapFacts, basetypes.SourceBindingGapSyntaxFact{Reason: gap.Reason, Target: operationSyntaxFact(target, source)})
			}
		}
	}
	var visit func(*tsitter.Node)
	visit = func(node *tsitter.Node) {
		collectReceiverUse(node, source, syntax, fact)
		fact.Accesses = append(fact.Accesses, sourceAccessFacts(node, source, syntax)...)
		if containsSyntaxKind(syntax.Calls, node.Type()) {
			fact.Calls = append(fact.Calls, callSyntaxFact(node, source, syntax, comments))
		}
		for index := uint32(0); index < node.ChildCount(); index++ {
			visit(node.Child(int(index)))
		}
	}
	visit(operation)
	if containsSyntaxKind(syntax.Assignments, operation.Type()) {
		fact.Results = resultSyntaxFacts(operation, source, syntax, comments)
		markWrittenAccesses(operation, syntax, fact, comments)
	}
	if containsSyntaxKind(syntax.Returns, operation.Type()) && syntaxReturnAllowed(operation, syntax) {
		fact.Returns, fact.TransparentReturns = syntaxReturnValues(operation, source, syntax, comments)
		forwardedReturnBinding(operation, source, syntax, fact, comments)
		fact.ProjectedReturns = projectedReturnBindings(operation, source, syntax, comments)
	}
	if syntaxImplicitReturn(operation, syntax) {
		fact.Returns = append(fact.Returns, operationSyntaxFact(operation, source))
		if value := syntaxTransparentValue(operation, syntax, comments); value != nil && !value.Equal(operation) {
			fact.TransparentReturns = append(fact.TransparentReturns, basetypes.SourceReturnSyntaxFact{Expression: operationSyntaxFact(value, source), ReturnPosition: 0})
		}
		fact.ProjectedReturns = projectedValueBindings(operation, source, syntax, comments, 0)
	}
}

// forwardedReturnBinding keeps a multi-result forwarding call out of ordinary scalar return slots.
func forwardedReturnBinding(operation *tsitter.Node, source []byte, syntax SourceBindingSyntax, fact *basetypes.SourceOperationFact, comments []basetypes.SyntaxFact) {
	if syntax.ReturnArity == nil || len(fact.Returns) != 1 {
		return
	}
	count := syntax.ReturnArity(operation)
	values := syntaxValues(operation, syntax.Lists, comments)
	if count < 2 || len(values) != 1 {
		return
	}
	call := syntaxTransparentValue(values[0], syntax, comments)
	if call == nil || !containsSyntaxKind(syntax.Calls, call.Type()) {
		return
	}
	fact.ForwardedReturns = []basetypes.SourceForwardedReturnSyntaxFact{{Call: operationSyntaxFact(call, source), ResultCount: count}}
	fact.Returns, fact.TransparentReturns = nil, nil
}

// callSyntaxFact preserves direct argument positions and explicit keyword names.
func callSyntaxFact(call *tsitter.Node, source []byte, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) basetypes.SourceCallSyntaxFact {
	fact := basetypes.SourceCallSyntaxFact{Call: operationSyntaxFact(call, source)}
	if receiver := call.ChildByFieldName(syntax.CallReceiverField); receiver != nil {
		fact.Receiver = operationSyntaxFact(receiver, source)
	}
	function := call.ChildByFieldName(syntax.FunctionField)
	if function == nil && syntax.FunctionFirst && call.NamedChildCount() > 0 {
		function = call.NamedChild(0)
	}
	if function != nil && containsSyntaxKind(syntax.MemberCalls, function.Type()) {
		receiver := function.ChildByFieldName(syntax.ReceiverField)
		if receiver == nil && syntax.ReceiverFirst && function.NamedChildCount() > 0 {
			receiver = function.NamedChild(0)
		}
		if receiver != nil {
			fact.Receiver = operationSyntaxFact(receiver, source)
		}
	}
	arguments := call.ChildByFieldName(syntax.ArgumentsField)
	if len(syntax.ArgumentsPath) != 0 {
		arguments = syntaxNodePath(call, syntax.ArgumentsPath)
	}
	if arguments == nil {
		return fact
	}
	position := 0
	for index := uint32(0); index < arguments.NamedChildCount(); index++ {
		argument := arguments.NamedChild(int(index))
		if occurrenceIsOpaque(argument, nil, comments) {
			continue
		}
		if values, ok := expandedMappingArguments(argument, source, syntax, comments); ok {
			fact.Arguments = append(fact.Arguments, values...)
			if syntax.NamedConsumesPosition {
				position += len(values)
			}
			continue
		}
		if values, ok := expandedSequenceValues(argument, syntax, comments); ok {
			for _, value := range values {
				fact.Arguments = append(fact.Arguments, basetypes.SourceArgumentSyntaxFact{Position: basetypes.ParameterIndexFromZeroBased(position), Expression: operationSyntaxFact(value, source)})
				position++
			}
			continue
		}
		value := argument
		item := basetypes.SourceArgumentSyntaxFact{Position: basetypes.ParameterIndexFromZeroBased(position), Expanded: containsSyntaxKind(syntax.ExpandedArguments, argument.Type())}
		if containsSyntaxKind(syntax.VariadicArguments, argument.Type()) && argument.NamedChildCount() == 1 {
			item.Variadic = true
			value = argument.NamedChild(0)
		}
		if containsSyntaxKind(syntax.ArgumentWrappers, argument.Type()) {
			value, item.Name, item.Expanded = wrappedArgumentValue(argument, source, syntax)
			if value == nil {
				continue
			}
		}
		if argument.Type() == syntax.NamedArgument {
			name := argument.ChildByFieldName(syntax.ArgumentNameField)
			value = argument.ChildByFieldName(syntax.ArgumentValueField)
			if name == nil || value == nil {
				continue
			}
			item.Name, item.Position = name.Content(source), 0
		}
		if item.Name != "" {
			item.Position = 0
		}
		if item.Name == "" || syntax.NamedConsumesPosition {
			position++
		}
		if syntax.TransparentValue != nil {
			value = syntaxTransparentValue(value, syntax, comments)
			if value == nil {
				continue
			}
		}
		item.Expression = operationSyntaxFact(value, source)
		if syntax.ArgumentReferenceMode != nil {
			item.ReferenceMode = syntax.ArgumentReferenceMode(value, source)
			if item.ReferenceMode == "" {
				item.ReferenceMode = syntax.ArgumentReferenceMode(argument, source)
			}
		}
		fact.Arguments = append(fact.Arguments, item)
	}
	return fact
}

// wrappedArgumentValue separates grammar-owned labels and excludes by-reference value claims.
func wrappedArgumentValue(argument *tsitter.Node, source []byte, syntax SourceBindingSyntax) (*tsitter.Node, string, bool) {
	if argument.NamedChildCount() == 0 {
		if value := receiverArgumentToken(argument, syntax); value != nil {
			return value, "", false
		}
		return nil, "", true
	}
	value := argument.NamedChild(int(argument.NamedChildCount() - 1))
	name := ""
	if label := argument.ChildByFieldName(syntax.ArgumentNameField); label != nil {
		name = label.Content(source)
	}
	if syntax.ArgumentNameSeparator != "" && syntaxHasChildKind(argument, []string{syntax.ArgumentNameSeparator}) && argument.NamedChildCount() > 1 {
		name = argument.NamedChild(0).Content(source)
	}
	expanded := false
	for index := uint32(0); index < argument.ChildCount(); index++ {
		expanded = expanded || containsSyntaxKind(syntax.ArgumentModifiers, argument.Child(int(index)).Type())
	}
	return value, name, expanded
}

// expandedSequenceValues unwraps only grammar-declared fixed sequences without nested unpacking.
func expandedSequenceValues(argument *tsitter.Node, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) ([]*tsitter.Node, bool) {
	if containsSyntaxKind(syntax.ArgumentWrappers, argument.Type()) && argument.NamedChildCount() == 1 {
		argument = argument.NamedChild(0)
	}
	if !containsSyntaxKind(syntax.SequenceExpansions, argument.Type()) || argument.NamedChildCount() != 1 {
		return nil, false
	}
	sequence := syntaxTransparentValue(argument.NamedChild(0), syntax, comments)
	if sequence == nil || !containsSyntaxKind(syntax.ExpansionSequences, sequence.Type()) || !sequenceSlotsComplete(sequence, syntax.SequenceSeparator, comments) {
		return nil, false
	}
	values := syntaxValues(sequence, nil, comments)
	for index, value := range values {
		if containsSyntaxKind(syntax.SequenceElementWrappers, value.Type()) {
			children := syntaxValues(value, nil, comments)
			if len(children) != 1 {
				return nil, false
			}
			value = children[0]
			values[index] = value
		}
		if containsSyntaxKind(syntax.ExpandedArguments, value.Type()) {
			return nil, false
		}
	}
	return values, true
}

// syntaxValues flattens only grammar-declared expression lists.
func syntaxValues(node *tsitter.Node, lists []string, comments []basetypes.SyntaxFact) []*tsitter.Node {
	if node == nil {
		return nil
	}
	var result []*tsitter.Node
	for index := uint32(0); index < node.NamedChildCount(); index++ {
		child := node.NamedChild(int(index))
		if child.Inner().IsExtra() || occurrenceIsOpaque(child, nil, comments) {
			continue
		}
		if containsSyntaxKind(lists, child.Type()) {
			result = append(result, syntaxValues(child, lists, comments)...)
		} else {
			result = append(result, child)
		}
	}
	return result
}

// assignmentValues unwraps expression lists while retaining scalar expression identity.
func assignmentValues(node *tsitter.Node, lists []string, comments []basetypes.SyntaxFact) []*tsitter.Node {
	if node == nil {
		return nil
	}
	if containsSyntaxKind(lists, node.Type()) {
		return syntaxValues(node, lists, comments)
	}
	return []*tsitter.Node{node}
}

// resultSyntaxFacts associates only direct RHS calls with their real LHS receivers.
func resultSyntaxFacts(node *tsitter.Node, source []byte, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) []basetypes.SourceResultSyntaxFact {
	left, right := assignmentSyntaxValues(node, syntax, comments)
	if len(left) == 0 || len(right) == 0 || len(right) != 1 && len(left) != len(right) {
		return nil
	}
	var result []basetypes.SourceResultSyntaxFact
	for index, target := range left {
		call, position := right[0], index
		if len(right) > 1 {
			call, position = right[index], 0
		}
		call = syntaxTransparentValue(call, syntax, comments)
		if call != nil && containsSyntaxKind(syntax.Calls, call.Type()) {
			result = append(result, basetypes.SourceResultSyntaxFact{Call: operationSyntaxFact(call, source), Target: operationSyntaxFact(target, source), TargetKind: sourceResultTargetKind(target, syntax), ReturnPosition: position, Ignored: containsSyntaxKind(syntax.IgnoredTargets, target.Content(source))})
			result = append(result, projectedResultBindings(sourceProjectionInput{Call: call, Target: target, Position: position}, source, syntax, comments)...)
		}
	}
	return result
}

// assignmentFieldValues preserves repeated grammar fields such as Go's var a, b declarations.
func assignmentFieldValues(node *tsitter.Node, field string, lists []string, comments []basetypes.SyntaxFact) []*tsitter.Node {
	if field == "" {
		return nil
	}
	var values []*tsitter.Node
	for index := uint32(0); index < node.ChildCount(); index++ {
		if node.FieldNameForChild(int(index)) == field {
			values = append(values, assignmentValues(node.Child(int(index)), lists, comments)...)
		}
	}
	return values
}

// assignmentSyntaxValues resolves the unique grammar-owned assignment sides for all binding consumers.
func assignmentSyntaxValues(node *tsitter.Node, syntax SourceBindingSyntax, comments []basetypes.SyntaxFact) ([]*tsitter.Node, []*tsitter.Node) {
	leftField, rightField := syntax.LeftField, syntax.RightField
	rightLast := false
	var leftPath []string
	for _, fields := range syntax.AssignmentFields {
		if fields.Kind == node.Type() {
			leftField, rightField = fields.Left, fields.Right
			rightLast = fields.RightLast
			leftPath = fields.LeftPath
		}
	}
	left := assignmentFieldValues(node, leftField, syntax.Lists, comments)
	if len(left) == 0 && len(leftPath) != 0 {
		left = assignmentValues(syntaxNodePath(node, leftPath), syntax.Lists, comments)
	}
	right := assignmentFieldValues(node, rightField, syntax.Lists, comments)
	if rightLast && node.NamedChildCount() > 1 {
		right = assignmentValues(node.NamedChild(int(node.NamedChildCount()-1)), syntax.Lists, comments)
	}
	return left, right
}
