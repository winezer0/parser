package c_lang

import "github.com/winezer0/parser/pipeline"

const (
	operationCallableKind0   = "function_definition"
	operationArgumentsField  = "arguments"
	operationDeclaratorField = "declarator"
	operationValueField      = "value"
	operationLeftField       = "left"
	operationRightField      = "right"
)

// SourceBindingSyntax declares C's direct argument and single-value return relationships.
func (*CHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{ArgumentReferenceMode: sourceReferenceMode, Accesses: sourceAccessSyntax(), DirectTargets: []string{"identifier"},
		Calls: []string{operationSyntaxCallExpression}, ArgumentsField: operationArgumentsField,
		Assignments: []string{operationSyntaxInitDeclarator, operationSyntaxAssignmentExpression}, LeftField: operationLeftField, RightField: operationRightField,
		AssignmentFields:  []pipeline.SourceAssignmentFields{{Kind: operationSyntaxInitDeclarator, Left: operationDeclaratorField, Right: operationValueField}},
		Returns:           []string{operationSyntaxReturnStatement},
		TransparentValues: []string{operationSyntaxParenthesizedValue},
	}
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*CHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0}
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
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*CHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxInitDeclarator, operationSyntaxAssignmentExpression, operationSyntaxCallExpression, operationSyntaxReturnStatement, operationSyntaxFieldExpression, operationSyntaxBinaryExpression, operationSyntaxSubscriptExpression, operationSyntaxUnaryExpression}, Scopes: []string{operationSyntaxCompoundStatement}}
}
