package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

const (
	operationCallableKind0 = "function_definition"
	operationCallableKind1 = "lambda"
	operationCallableName  = "identifier"
)

const (
	operationArgumentsField     = "arguments"
	operationLeftField          = "left"
	operationRightField         = "right"
	operationKeywordArgument    = "keyword_argument"
	operationArgumentNameField  = "name"
	operationArgumentValueField = "value"
	operationListSplat          = "list_splat"
	operationDictionarySplat    = "dictionary_splat"
	operationTuple              = "tuple"
	operationList               = "list"
	operationMapping            = "dictionary"
	operationMappingEntry       = "pair"
	operationMappingKeyField    = "key"
)

// SourceBindingSyntax declares explicit Python arguments and fixed sequence unpacking.
func (*PyHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{Accesses: sourceAccessSyntax(), Projections: sourceProjectionSyntax(), Calls: []string{operationSyntaxCall}, ArgumentsField: operationArgumentsField, Assignments: []string{operationSyntaxAssignment}, LeftField: operationLeftField, RightField: operationRightField, Returns: []string{operationSyntaxReturnStatement}, NamedArgument: operationKeywordArgument, ArgumentNameField: operationArgumentNameField, ArgumentValueField: operationArgumentValueField, ExpandedArguments: []string{operationListSplat, operationDictionarySplat}, SequenceExpansions: []string{operationListSplat}, ExpansionSequences: []string{operationTuple, operationList}, FunctionField: pyFunctionField, MemberCalls: []string{operationSyntaxAttribute}, ReceiverField: pyObjectField, TransparentValues: []string{operationSyntaxParenthesizedValue}, MappingExpansion: &pipeline.SourceMappingExpansionSyntax{Expansion: operationDictionarySplat, Mapping: operationMapping, Entry: operationMappingEntry, KeyField: operationMappingKeyField, ValueField: operationArgumentValueField, KeyName: sourceMappingKey}, BindingGaps: []pipeline.SourceBindingGapSyntax{
		{OperationKind: operationSyntaxAssignment, Reason: basetypes.SourceGapSequenceProjection, TargetKinds: []string{sourceProjectionListSplatPattern, operationListSplat}, RequireTarget: true},
		{OperationKind: operationSyntaxReturnStatement, Reason: basetypes.SourceGapSequenceProjection, TargetKinds: []string{operationListSplat}, RequireTarget: true},
	}, DirectTargets: []string{operationCallableName}}
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*PyHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0, operationCallableKind1}
}

const (
	operationSyntaxAssignment          = "assignment"
	operationSyntaxParenthesizedValue  = "parenthesized_expression"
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
