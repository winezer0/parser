package rust

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxLetDeclaration       = "let_declaration"
	operationSyntaxAssignmentExpression = "assignment_expression"
	operationSyntaxCallExpression       = "call_expression"
	operationSyntaxReturnExpression     = "return_expression"
	operationSyntaxFieldExpression      = "field_expression"
	operationSyntaxBinaryExpression     = "binary_expression"
	operationSyntaxIndexExpression      = "index_expression"
	operationSyntaxUnaryExpression      = "unary_expression"
	operationSyntaxBlock                = "block"
	operationSyntaxClosureExpression    = "closure_expression"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*RustHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxLetDeclaration, operationSyntaxAssignmentExpression, operationSyntaxCallExpression, operationSyntaxReturnExpression, operationSyntaxFieldExpression, operationSyntaxBinaryExpression, operationSyntaxIndexExpression, operationSyntaxUnaryExpression}, Scopes: []string{operationSyntaxBlock, operationSyntaxClosureExpression}}
}
