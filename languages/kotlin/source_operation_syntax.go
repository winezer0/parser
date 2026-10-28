package kotlin

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxPropertyDeclaration      = "property_declaration"
	operationSyntaxAssignment               = "assignment"
	operationSyntaxCallExpression           = "call_expression"
	operationSyntaxJumpExpression           = "jump_expression"
	operationSyntaxNavigationExpression     = "navigation_expression"
	operationSyntaxIndexingExpression       = "indexing_expression"
	operationSyntaxAdditiveExpression       = "additive_expression"
	operationSyntaxMultiplicativeExpression = "multiplicative_expression"
	operationSyntaxElvisExpression          = "elvis_expression"
	operationSyntaxFunctionBody             = "function_body"
	operationSyntaxLambdaLiteral            = "lambda_literal"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*KtHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxPropertyDeclaration, operationSyntaxAssignment, operationSyntaxCallExpression, operationSyntaxJumpExpression, operationSyntaxNavigationExpression, operationSyntaxIndexingExpression, operationSyntaxAdditiveExpression, operationSyntaxMultiplicativeExpression, operationSyntaxElvisExpression}, Scopes: []string{operationSyntaxFunctionBody, operationSyntaxLambdaLiteral}}
}
