package csharp

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxVariableDeclarator        = "variable_declarator"
	operationSyntaxAssignmentExpression      = "assignment_expression"
	operationSyntaxInvocationExpression      = "invocation_expression"
	operationSyntaxReturnStatement           = "return_statement"
	operationSyntaxMemberAccessExpression    = "member_access_expression"
	operationSyntaxBinaryExpression          = "binary_expression"
	operationSyntaxElementAccessExpression   = "element_access_expression"
	operationSyntaxPrefixUnaryExpression     = "prefix_unary_expression"
	operationSyntaxBlock                     = "block"
	operationSyntaxLambdaExpression          = "lambda_expression"
	operationSyntaxAnonymousMethodExpression = "anonymous_method_expression"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*CSharpHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxVariableDeclarator, operationSyntaxAssignmentExpression, operationSyntaxInvocationExpression, operationSyntaxReturnStatement, operationSyntaxMemberAccessExpression, operationSyntaxBinaryExpression, operationSyntaxElementAccessExpression, operationSyntaxPrefixUnaryExpression}, Scopes: []string{operationSyntaxBlock, operationSyntaxLambdaExpression, operationSyntaxAnonymousMethodExpression}}
}
