package python

import "github.com/winezer0/parser/pipeline"

const (
	operationSyntaxAssignment          = "assignment"
	operationSyntaxAugmentedAssignment = "augmented_assignment"
	operationSyntaxCall                = "call"
	operationSyntaxReturnStatement     = "return_statement"
	operationSyntaxAttribute           = "attribute"
	operationSyntaxBinaryOperator      = "binary_operator"
	operationSyntaxSubscript           = "subscript"
	operationSyntaxUnaryOperator       = "unary_operator"
	operationSyntaxBlock               = "block"
	operationSyntaxFunctionDefinition  = "function_definition"
	operationSyntaxLambda              = "lambda"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*PyHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxAssignment, operationSyntaxAugmentedAssignment, operationSyntaxCall, operationSyntaxReturnStatement, operationSyntaxAttribute, operationSyntaxBinaryOperator, operationSyntaxSubscript, operationSyntaxUnaryOperator}, Scopes: []string{operationSyntaxBlock, operationSyntaxFunctionDefinition, operationSyntaxLambda}}
}
