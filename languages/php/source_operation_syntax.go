package php

import "github.com/winezer0/parser/pipeline"

const (
	operationCallableKind0     = "function_definition"
	operationCallableKind1     = "method_declaration"
	operationCallableKind2     = "anonymous_function"
	operationCallableKind3     = "arrow_function"
	operationArgumentsField    = "arguments"
	operationArgument          = "argument"
	operationNameField         = "name"
	operationLeftField         = "left"
	operationRightField        = "right"
	operationUnpacking         = "variadic_unpacking"
	operationReference         = "reference_modifier"
	operationVariadicParameter = "variadic_parameter"
	operationArrayCreation     = "array_creation_expression"
	operationArrayElement      = "array_element_initializer"
)

// SourceBindingSyntax declares PHP values and keeps unknown unpacking and reference arguments uncertain.
func (*PhpHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{Receiver: sourceReceiverSyntax(), Accesses: sourceAccessSyntax(), Projections: sourceProjectionSyntax(),
		Calls: []string{operationSyntaxFunctionCallExpression, operationSyntaxMemberCallExpression, operationSyntaxScopedCallExpression, phpObjectCreationExpression}, ArgumentsPath: []string{operationArgumentsField}, CallReceiverField: sourceAccessObject,
		Assignments: []string{operationSyntaxAssignmentExpression}, LeftField: operationLeftField, RightField: operationRightField,
		Returns: []string{operationSyntaxReturnStatement}, ArgumentWrappers: []string{operationArgument}, ArgumentNameField: operationNameField,
		ArgumentModifiers:  []string{operationUnpacking, operationReference},
		SequenceExpansions: []string{operationUnpacking}, ExpansionSequences: []string{operationArrayCreation},
		SequenceElementWrappers: []string{operationArrayElement}, ExpandedArguments: []string{operationUnpacking},
		TransparentValues: []string{operationSyntaxParenthesizedValue},
		DirectTargets:     []string{sourceProjectionVariableName},
	}
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*PhpHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0, operationCallableKind1, operationCallableKind2, operationCallableKind3}
}

const (
	operationSyntaxAssignmentExpression          = "assignment_expression"
	operationSyntaxParenthesizedValue            = "parenthesized_expression"
	operationSyntaxAugmentedAssignmentExpression = "augmented_assignment_expression"
	operationSyntaxFunctionCallExpression        = "function_call_expression"
	operationSyntaxMemberCallExpression          = "member_call_expression"
	operationSyntaxScopedCallExpression          = "scoped_call_expression"
	operationSyntaxReturnStatement               = "return_statement"
	operationSyntaxMemberAccessExpression        = "member_access_expression"
	operationSyntaxBinaryExpression              = "binary_expression"
	operationSyntaxSubscriptExpression           = "subscript_expression"
	operationSyntaxCompoundStatement             = "compound_statement"
	operationSyntaxAnonymousFunction             = "anonymous_function"
	operationSyntaxArrowFunction                 = "arrow_function"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*PhpHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxAssignmentExpression, operationSyntaxAugmentedAssignmentExpression, operationSyntaxFunctionCallExpression, operationSyntaxMemberCallExpression, operationSyntaxScopedCallExpression, operationSyntaxReturnStatement, operationSyntaxMemberAccessExpression, operationSyntaxBinaryExpression, operationSyntaxSubscriptExpression}, Scopes: []string{operationSyntaxCompoundStatement, operationSyntaxAnonymousFunction, operationSyntaxArrowFunction}}
}
