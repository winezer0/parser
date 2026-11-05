package java

import "github.com/winezer0/parser/pipeline"

const (
	operationCallableKind0  = "method_declaration"
	operationCallableKind1  = "constructor_declaration"
	operationCallableKind2  = "lambda_expression"
	operationArgumentsField = "arguments"
	operationLeftField      = "left"
	operationRightField     = "right"
	operationNameField      = "name"
	operationValueField     = "value"
	operationBodyField      = "body"
	operationIdentifierKind = "identifier"
)

// SourceBindingSyntax declares direct Java call, assignment and return slots.
func (*JavaHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{Receiver: sourceReceiverSyntax(), Accesses: sourceAccessSyntax(), DirectTargets: []string{"identifier"},
		Calls: []string{operationSyntaxMethodInvocation}, CallReceiverField: sourceAccessObject, ArgumentsField: operationArgumentsField,
		Assignments: []string{operationSyntaxVariableDeclarator, operationSyntaxAssignmentExpression}, LeftField: operationLeftField, RightField: operationRightField,
		AssignmentFields:    []pipeline.SourceAssignmentFields{{Kind: operationSyntaxVariableDeclarator, Left: operationNameField, Right: operationValueField}},
		Returns:             []string{operationSyntaxReturnStatement},
		ImplicitReturnField: operationBodyField, ImplicitReturnOwners: []string{operationCallableKind2}, ImplicitReturnValues: []string{operationIdentifierKind},
		TransparentValues: []string{operationSyntaxParenthesizedValue},
	}
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*JavaHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0, operationCallableKind1, operationCallableKind2}
}

const (
	operationSyntaxVariableDeclarator   = "variable_declarator"
	operationSyntaxParenthesizedValue   = "parenthesized_expression"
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
