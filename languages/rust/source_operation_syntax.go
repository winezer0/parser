package rust

import (
	"github.com/winezer0/parser/modelutils/callsyntax"
	"github.com/winezer0/parser/pipeline"
)

const (
	operationCallableKind0    = "function_item"
	operationCallableKind1    = "closure_expression"
	operationArgumentsField   = "arguments"
	operationFunctionField    = "function"
	operationValueField       = "value"
	operationPatternField     = "pattern"
	operationLeftField        = "left"
	operationRightField       = "right"
	rustSelfParameterKind     = "self_parameter"
	rustSelfToken             = "self"
	rustParameterKind         = "parameter"
	rustVariadicParameterKind = "variadic_parameter"
	rustIdentifierKind        = "identifier"
	rustReferenceKind         = "reference_expression"
	rustTupleKind             = "tuple_expression"
	rustReturnBodyField       = "body"
)

// SourceBindingSyntax preserves Rust direct values and explicit returns without flattening tuples.
func (*RustHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{ArgumentReferenceMode: sourceReferenceMode, Accesses: sourceAccessSyntax(), Projections: sourceProjectionSyntax(),
		Calls: []string{operationSyntaxCallExpression}, ArgumentsField: operationArgumentsField,
		Assignments: []string{operationSyntaxLetDeclaration, operationSyntaxAssignmentExpression}, LeftField: operationLeftField, RightField: operationRightField,
		AssignmentFields: []pipeline.SourceAssignmentFields{{Kind: operationSyntaxLetDeclaration, Left: operationPatternField, Right: operationValueField}},
		Returns:          []string{operationSyntaxReturnExpression}, FunctionField: operationFunctionField, MemberCalls: []string{operationSyntaxFieldExpression}, ReceiverField: operationValueField,
		ImplicitReturnBlocks: []string{operationSyntaxBlock}, ImplicitReturnOwners: []string{operationCallableKind0, operationCallableKind1},
		ImplicitReturnValues:    []string{rustIdentifierKind, operationSyntaxCallExpression, operationSyntaxFieldExpression, rustReferenceKind, rustTupleKind, operationSyntaxBinaryExpression, operationSyntaxParenthesizedValue},
		ImplicitReturnPredicate: rustTailReturnValue,
		DirectTargets:           []string{rustIdentifierKind}, ImplicitReturnField: rustReturnBodyField,
		TransparentValues: []string{operationSyntaxParenthesizedValue},
	}
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*RustHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0, operationCallableKind1, callsyntax.RustAsyncBlock}
}

const (
	operationSyntaxLetDeclaration       = "let_declaration"
	operationSyntaxParenthesizedValue   = "parenthesized_expression"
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
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxLetDeclaration, operationSyntaxAssignmentExpression, operationSyntaxCallExpression, operationSyntaxReturnExpression, operationSyntaxFieldExpression, operationSyntaxBinaryExpression, operationSyntaxIndexExpression, operationSyntaxUnaryExpression}, Scopes: []string{operationSyntaxBlock, operationSyntaxClosureExpression, callsyntax.RustAsyncBlock}}
}
