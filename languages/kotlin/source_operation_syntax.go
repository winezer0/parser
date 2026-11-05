package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsitter"
)

const (
	operationCallableKind0            = "function_declaration"
	operationCallableKind1            = "secondary_constructor"
	operationCallableKind2            = "lambda_literal"
	operationCallableKind3            = "anonymous_function"
	operationCallSuffix               = "call_suffix"
	operationValueArguments           = "value_arguments"
	operationValueArgument            = "value_argument"
	operationVariableDeclaration      = "variable_declaration"
	operationIdentifier               = "simple_identifier"
	operationAssignToken              = "="
	operationSpread                   = "spread_expression"
	operationReturnToken              = "return"
	operationLabel                    = "label"
	operationMultiVariableDeclaration = "multi_variable_declaration"
	operationReturnStatements         = "statements"
)

// SourceBindingSyntax follows Kotlin's explicit child paths and rejects labelled return ambiguity.
func (*KtHandler) SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{Receiver: sourceReceiverSyntax(), Accesses: sourceAccessSyntax(), DirectTargets: []string{"simple_identifier"},
		BindingGaps: []pipeline.SourceBindingGapSyntax{{OperationKind: operationSyntaxPropertyDeclaration, Path: []string{operationMultiVariableDeclaration}, Reason: basetypes.SourceGapComponentCalls, TargetNodes: ktComponentTargets}},
		Calls:       []string{operationSyntaxCallExpression}, ArgumentsPath: []string{operationCallSuffix, operationValueArguments},
		FunctionFirst: true, MemberCalls: []string{operationSyntaxNavigationExpression}, ReceiverFirst: true,
		ArgumentWrappers: []string{operationValueArgument}, ArgumentNameSeparator: operationAssignToken, ArgumentModifiers: []string{operationSpread}, NamedConsumesPosition: true,
		Assignments: []string{operationSyntaxPropertyDeclaration, operationSyntaxAssignment}, AssignmentFields: []pipeline.SourceAssignmentFields{{Kind: operationSyntaxPropertyDeclaration, LeftPath: []string{operationVariableDeclaration, operationIdentifier}, RightLast: true}, {Kind: operationSyntaxAssignment, LeftPath: []string{sourceAccessDirectlyAssignableExpression}, RightLast: true}},
		Returns: []string{operationSyntaxJumpExpression}, ReturnIntroducers: []string{operationReturnToken}, ReturnModifiers: []string{operationLabel},
		ReturnPredicate:      ktDirectCallableReturn,
		ImplicitReturnBlocks: []string{operationReturnStatements}, ImplicitReturnOwners: []string{operationCallableKind2}, ImplicitReturnValues: []string{operationIdentifier},
		TransparentValues: []string{operationSyntaxParenthesizedValue},
	}
}

func ktComponentTargets(node *tsitter.Node) []*tsitter.Node {
	var targets []*tsitter.Node
	for index := uint32(0); node != nil && index < node.NamedChildCount(); index++ {
		declaration := node.NamedChild(int(index))
		if declaration.Type() != operationVariableDeclaration {
			continue
		}
		for childIndex := uint32(0); childIndex < declaration.NamedChildCount(); childIndex++ {
			identifier := declaration.NamedChild(int(childIndex))
			if identifier.Type() == operationIdentifier {
				targets = append(targets, identifier)
				break
			}
		}
	}
	return targets
}

// SourceCallableSyntax declares callable ownership boundaries for source occurrences.
func (*KtHandler) SourceCallableSyntax() []string {
	return []string{operationCallableKind0, operationCallableKind1, operationCallableKind2, operationCallableKind3}
}

const (
	operationSyntaxPropertyDeclaration      = "property_declaration"
	operationSyntaxParenthesizedValue       = "parenthesized_expression"
	operationSyntaxAssignment               = "assignment"
	operationSyntaxCallExpression           = "call_expression"
	operationSyntaxJumpExpression           = "jump_expression"
	operationSyntaxNavigationExpression     = "navigation_expression"
	operationSyntaxIndexingExpression       = "indexing_expression"
	operationSyntaxAdditiveExpression       = "additive_expression"
	operationSyntaxMultiplicativeExpression = "multiplicative_expression"
	operationSyntaxElvisExpression          = "elvis_expression"
	operationSyntaxFunctionBody             = "function_body"
	operationSyntaxLambdaLiteral            = "lambda_literal"
)

// SourceOperationSyntax declares exact operation and scope kinds for this grammar.
func (*KtHandler) SourceOperationSyntax() pipeline.SourceOperationSyntax {
	return pipeline.SourceOperationSyntax{Operations: []string{operationSyntaxPropertyDeclaration, operationSyntaxAssignment, operationSyntaxCallExpression, operationSyntaxJumpExpression, operationSyntaxNavigationExpression, operationSyntaxIndexingExpression, operationSyntaxAdditiveExpression, operationSyntaxMultiplicativeExpression, operationSyntaxElvisExpression}, Scopes: []string{operationSyntaxFunctionBody, operationSyntaxLambdaLiteral}}
}
