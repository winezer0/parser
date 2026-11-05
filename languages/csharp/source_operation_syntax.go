package csharp

import "github.com/winezer0/parser/pipeline"

const (
	operationCallableKind0  = "method_declaration"
	operationCallableKind1  = "constructor_declaration"
	operationCallableKind2  = "local_function_statement"
	operationCallableKind3  = "lambda_expression"
	operationCallableKind4  = "anonymous_method_expression"
	operationArgumentsField = "arguments"
	operationFunctionField  = "function"
	operationArgument       = "argument"
	operationNameField      = "name"
	operationLeftField      = "left"
	operationRightField     = "right"
	operationRef            = "ref"
	operationReadonly       = "readonly"
	operationOut            = "out"
	operationIn             = "in"
	csParameterListKind     = "parameter_list"
	csReturnBodyField       = "body"
	csReturnIdentifier      = "identifier"
)

// SourceBindingSyntax declares direct C# values while retaining by-reference arguments as gaps.
func (*CSharpHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{ArgumentReferenceMode: sourceReferenceMode, Receiver: sourceReceiverSyntax(), Accesses: sourceAccessSyntax(), Projections: sourceProjectionSyntax(),
		Calls: []string{operationSyntaxInvocationExpression}, ArgumentsField: operationArgumentsField,
		FunctionField: operationFunctionField, MemberCalls: []string{operationSyntaxMemberAccessExpression}, ReceiverField: sourceAccessExpression,
		Assignments: []string{operationSyntaxVariableDeclarator, operationSyntaxAssignmentExpression}, LeftField: operationLeftField, RightField: operationRightField,
		AssignmentFields: []pipeline.SourceAssignmentFields{{Kind: operationSyntaxVariableDeclarator, Left: operationNameField, LeftPath: []string{sourceProjectionTuplePattern}, RightLast: true}},
		Returns:          []string{operationSyntaxReturnStatement}, ArgumentWrappers: []string{operationArgument}, ArgumentNameField: operationNameField,
		ArgumentModifiers: []string{operationRef, operationOut, operationIn}, NamedConsumesPosition: true,
		DirectTargets: []string{csReturnIdentifier}, ImplicitReturnField: csReturnBodyField, ImplicitReturnOwners: []string{operationCallableKind3}, ImplicitReturnValues: []string{csReturnIdentifier},
		TransparentValues: []string{operationSyntaxParenthesizedValue},
	}
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*CSharpHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0, operationCallableKind1, operationCallableKind2, operationCallableKind3, operationCallableKind4}
}

const (
	operationSyntaxVariableDeclarator        = "variable_declarator"
	operationSyntaxParenthesizedValue        = "parenthesized_expression"
	operationSyntaxAssignmentExpression      = "assignment_expression"
	operationSyntaxInvocationExpression      = "invocation_expression"
	operationSyntaxReturnStatement           = "return_statement"
	operationSyntaxMemberAccessExpression    = "member_access_expression"
	operationSyntaxBinaryExpression          = "binary_expression"
	operationSyntaxElementAccessExpression   = "element_access_expression"
	operationSyntaxPrefixUnaryExpression     = "prefix_unary_expression"
	operationSyntaxBlock                     = "block"
	operationSyntaxLambdaExpression          = "lambda_expression"
	operationSyntaxAnonymousMethodExpression = "anonymous_method_expression"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*CSharpHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxVariableDeclarator, operationSyntaxAssignmentExpression, operationSyntaxInvocationExpression, operationSyntaxReturnStatement, operationSyntaxMemberAccessExpression, operationSyntaxBinaryExpression, operationSyntaxElementAccessExpression, operationSyntaxPrefixUnaryExpression}, Scopes: []string{operationSyntaxBlock, operationSyntaxLambdaExpression, operationSyntaxAnonymousMethodExpression}}
}
