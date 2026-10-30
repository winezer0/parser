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
	operationSyntaxFunctionLiteral     = "func_literal"
	operationSyntaxFunctionDeclaration = "function_declaration"
	operationSyntaxMethodDeclaration   = "method_declaration"
	operationSyntaxArgumentsField      = "arguments"
	operationSyntaxLeftField           = "left"
	operationSyntaxRightField          = "right"
	operationSyntaxExpressionList      = "expression_list"
	operationSyntaxVariadicArgument    = "variadic_argument"
	operationSyntaxBlankIdentifier     = "_"
	operationSyntaxVariadicParameter   = "variadic_parameter_declaration"
	operationSyntaxFunctionField       = "function"
	operationSyntaxOperandField        = "operand"
	operationSyntaxNameField           = "name"
	operationSyntaxValueField          = "value"
	operationSyntaxParenthesizedValue  = "parenthesized_expression"
)

// SourceBindingSyntax declares direct Go argument, assignment and return slot syntax.
func (*GoHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{Accesses: sourceAccessSyntax(), DirectTargets: []string{"identifier"}, Calls: []string{operationSyntaxCallExpression}, ArgumentsField: operationSyntaxArgumentsField, Assignments: []string{operationSyntaxShortVarDeclaration, operationSyntaxAssignmentStatement, operationSyntaxVarSpec}, LeftField: operationSyntaxLeftField, RightField: operationSyntaxRightField, Lists: []string{operationSyntaxExpressionList}, Returns: []string{operationSyntaxReturnStatement}, ReturnArity: goDeclaredReturnArity, VariadicArguments: []string{operationSyntaxVariadicArgument}, IgnoredTargets: []string{operationSyntaxBlankIdentifier}, FunctionField: operationSyntaxFunctionField, MemberCalls: []string{operationSyntaxSelectorExpression}, ReceiverField: operationSyntaxOperandField, AssignmentFields: []pipeline.SourceAssignmentFields{{Kind: operationSyntaxVarSpec, Left: operationSyntaxNameField, Right: operationSyntaxValueField}}, TransparentValues: []string{operationSyntaxParenthesizedValue}}
}

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*GoHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxShortVarDeclaration, operationSyntaxVarSpec, operationSyntaxAssignmentStatement, operationSyntaxCallExpression, operationSyntaxReturnStatement, operationSyntaxSelectorExpression, operationSyntaxBinaryExpression, operationSyntaxIndexExpression, operationSyntaxUnaryExpression}, Scopes: []string{operationSyntaxBlock, operationSyntaxFunctionLiteral}, Callables: []string{operationSyntaxFunctionDeclaration, operationSyntaxMethodDeclaration, operationSyntaxFunctionLiteral}}
}
