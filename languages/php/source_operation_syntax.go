package php

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxAssignmentExpression          = "assignment_expression"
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
