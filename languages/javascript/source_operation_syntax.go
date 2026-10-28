package javascript

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxVariableDeclarator            = "variable_declarator"
	operationSyntaxAssignmentExpression          = "assignment_expression"
	operationSyntaxAugmentedAssignmentExpression = "augmented_assignment_expression"
	operationSyntaxCallExpression                = "call_expression"
	operationSyntaxReturnStatement               = "return_statement"
	operationSyntaxMemberExpression              = "member_expression"
	operationSyntaxBinaryExpression              = "binary_expression"
	operationSyntaxSubscriptExpression           = "subscript_expression"
	operationSyntaxUnaryExpression               = "unary_expression"
	operationSyntaxStatementBlock                = "statement_block"
	operationSyntaxFunctionExpression            = "function_expression"
	operationSyntaxArrowFunction                 = "arrow_function"
	operationSyntaxFunctionDeclaration           = "function_declaration"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*JSHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxVariableDeclarator, operationSyntaxAssignmentExpression, operationSyntaxAugmentedAssignmentExpression, operationSyntaxCallExpression, operationSyntaxReturnStatement, operationSyntaxMemberExpression, operationSyntaxBinaryExpression, operationSyntaxSubscriptExpression, operationSyntaxUnaryExpression}, Scopes: []string{operationSyntaxStatementBlock, operationSyntaxFunctionExpression, operationSyntaxArrowFunction, operationSyntaxFunctionDeclaration}}
}
