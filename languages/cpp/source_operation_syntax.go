package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

const (
	operationCallableKind0     = "function_definition"
	operationCallableKind1     = "lambda_expression"
	operationArgumentsField    = "arguments"
	operationFunctionField     = "function"
	operationDeclaratorField   = "declarator"
	operationValueField        = "value"
	operationLeftField         = "left"
	operationRightField        = "right"
	operationPackExpansion     = "parameter_pack_expansion"
	operationStructuredBinding = "structured_binding_declarator"
)

// SourceBindingSyntax declares C++ direct slots while keeping unknown pack expansion explicit.
func (*CppHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{ArgumentReferenceMode: sourceReferenceMode, Receiver: sourceReceiverSyntax(), Accesses: sourceAccessSyntax(), DirectTargets: []string{"identifier"},
		BindingGaps: []pipeline.SourceBindingGapSyntax{{OperationKind: operationSyntaxInitDeclarator, Path: []string{operationStructuredBinding}, Reason: basetypes.SourceGapStructuredBinding, TargetKinds: []string{"identifier"}}},
		Calls:       []string{operationSyntaxCallExpression}, ArgumentsField: operationArgumentsField,
		FunctionField: operationFunctionField, MemberCalls: []string{operationSyntaxFieldExpression}, ReceiverField: sourceAccessArgument,
		Assignments: []string{operationSyntaxInitDeclarator, operationSyntaxAssignmentExpression}, LeftField: operationLeftField, RightField: operationRightField,
		AssignmentFields: []pipeline.SourceAssignmentFields{{Kind: operationSyntaxInitDeclarator, Left: operationDeclaratorField, Right: operationValueField}},
		Returns:          []string{operationSyntaxReturnStatement}, ExpandedArguments: []string{operationPackExpansion},
		TransparentValues: []string{operationSyntaxParenthesizedValue},
	}
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*CppHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0, operationCallableKind1}
}

const (
	operationSyntaxInitDeclarator       = "init_declarator"
	operationSyntaxParenthesizedValue   = "parenthesized_expression"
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
