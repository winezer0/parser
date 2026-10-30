package javascript

import (
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/pipeline"
)

const (
	operationCallableKind0 = "function_declaration"
	operationCallableKind1 = "function_expression"
	operationCallableKind2 = "arrow_function"
	operationCallableKind3 = "method_definition"
	operationCallableKind4 = "generator_function_declaration"
	operationCallableKind5 = "generator_function"
	jsRestPattern          = "rest_pattern"
	jsRestPrefix           = "..."
)

// SourceBindingSyntax declares direct JavaScript call, assignment and return relationships.
func (*JSHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return jsts.SourceBindingSyntax()
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*JSHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0, operationCallableKind1, operationCallableKind2, operationCallableKind3, operationCallableKind4, operationCallableKind5}
}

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
