package cpp

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxInitDeclarator       = "init_declarator"
	operationSyntaxAssignmentExpression = "assignment_expression"
	operationSyntaxCallExpression       = "call_expression"
	operationSyntaxReturnStatement      = "return_statement"
	operationSyntaxFieldExpression      = "field_expression"
	operationSyntaxBinaryExpression     = "binary_expression"
	operationSyntaxSubscriptExpression  = "subscript_expression"
	operationSyntaxUnaryExpression      = "unary_expression"
	operationSyntaxCompoundStatement    = "compound_statement"
	operationSyntaxLambdaExpression     = "lambda_expression"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*CppHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxInitDeclarator, operationSyntaxAssignmentExpression, operationSyntaxCallExpression, operationSyntaxReturnStatement, operationSyntaxFieldExpression, operationSyntaxBinaryExpression, operationSyntaxSubscriptExpression, operationSyntaxUnaryExpression}, Scopes: []string{operationSyntaxCompoundStatement, operationSyntaxLambdaExpression}}
}
