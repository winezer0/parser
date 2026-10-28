package java

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxVariableDeclarator   = "variable_declarator"
	operationSyntaxAssignmentExpression = "assignment_expression"
	operationSyntaxMethodInvocation     = "method_invocation"
	operationSyntaxReturnStatement      = "return_statement"
	operationSyntaxFieldAccess          = "field_access"
	operationSyntaxBinaryExpression     = "binary_expression"
	operationSyntaxArrayAccess          = "array_access"
	operationSyntaxUnaryExpression      = "unary_expression"
	operationSyntaxBlock                = "block"
	operationSyntaxLambdaExpression     = "lambda_expression"
	operationSyntaxClassBody            = "class_body"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*JavaHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxVariableDeclarator, operationSyntaxAssignmentExpression, operationSyntaxMethodInvocation, operationSyntaxReturnStatement, operationSyntaxFieldAccess, operationSyntaxBinaryExpression, operationSyntaxArrayAccess, operationSyntaxUnaryExpression}, Scopes: []string{operationSyntaxBlock, operationSyntaxLambdaExpression, operationSyntaxClassBody}}
}
