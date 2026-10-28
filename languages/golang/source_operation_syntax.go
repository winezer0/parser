package golang

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxShortVarDeclaration = "short_var_declaration"
	operationSyntaxVarSpec             = "var_spec"
	operationSyntaxAssignmentStatement = "assignment_statement"
	operationSyntaxCallExpression      = "call_expression"
	operationSyntaxReturnStatement     = "return_statement"
	operationSyntaxSelectorExpression  = "selector_expression"
	operationSyntaxBinaryExpression    = "binary_expression"
	operationSyntaxIndexExpression     = "index_expression"
	operationSyntaxUnaryExpression     = "unary_expression"
	operationSyntaxBlock               = "block"
	operationSyntaxFunctionLiteral     = "function_literal"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*GoHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxShortVarDeclaration, operationSyntaxVarSpec, operationSyntaxAssignmentStatement, operationSyntaxCallExpression, operationSyntaxReturnStatement, operationSyntaxSelectorExpression, operationSyntaxBinaryExpression, operationSyntaxIndexExpression, operationSyntaxUnaryExpression}, Scopes: []string{operationSyntaxBlock, operationSyntaxFunctionLiteral}}
}
