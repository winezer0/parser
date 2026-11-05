package jsts

import "github.com/winezer0/parser/pipeline"

const (
	bindingCall                         = "call_expression"
	bindingArguments                    = "arguments"
	bindingDeclaration                  = "variable_declarator"
	bindingAssignment                   = "assignment_expression"
	bindingLeft                         = "left"
	bindingRight                        = "right"
	bindingName                         = "name"
	bindingValue                        = "value"
	bindingReturn                       = "return_statement"
	bindingIdentifier                   = "identifier"
	bindingBody                         = "body"
	bindingSpread                       = "spread_element"
	bindingFunction                     = "function"
	bindingMember                       = "member_expression"
	bindingObject                       = "object"
	bindingParentheses                  = "parenthesized_expression"
	bindingArray                        = "array"
	bindingComma                        = ","
	bindingThis                         = "this"
	bindingMethod                       = "method_definition"
	bindingClassBody                    = "class_body"
	bindingStatic                       = "static"
	bindingArrow                        = "arrow_function"
	bindingFunctionExpression           = "function_expression"
	bindingFunctionDeclaration          = "function_declaration"
	bindingGeneratorFunction            = "generator_function"
	bindingGeneratorFunctionDeclaration = "generator_function_declaration"
)

// SourceBindingSyntax owns the identical direct call and result grammar shared by JavaScript and TypeScript.
func SourceBindingSyntax() pipeline.SourceBindingSyntax {
	return pipeline.SourceBindingSyntax{Accesses: sourceAccessSyntax(), Projections: sourceProjectionSyntax(),
		Calls: []string{bindingCall}, ArgumentsField: bindingArguments,
		Assignments: []string{bindingDeclaration, bindingAssignment}, LeftField: bindingLeft, RightField: bindingRight,
		AssignmentFields: []pipeline.SourceAssignmentFields{{Kind: bindingDeclaration, Left: bindingName, Right: bindingValue}},
		Returns:          []string{bindingReturn}, ExpandedArguments: []string{bindingSpread},
		DirectTargets: []string{bindingIdentifier}, ImplicitReturnOwners: []string{bindingArrow},
		ImplicitReturnValues: []string{bindingIdentifier}, ImplicitReturnField: bindingBody,
		SequenceExpansions: []string{bindingSpread}, ExpansionSequences: []string{bindingArray}, SequenceSeparator: bindingComma,
		FunctionField: bindingFunction, MemberCalls: []string{bindingMember}, ReceiverField: bindingObject,
		TransparentValues: []string{bindingParentheses},
		Receiver: &pipeline.SourceReceiverSyntax{
			Kinds: []string{bindingThis}, Text: bindingThis, Owners: []string{bindingMethod},
			Barriers:     []string{bindingArrow, bindingFunctionExpression, bindingFunctionDeclaration, bindingGeneratorFunction, bindingGeneratorFunctionDeclaration},
			OwnerParents: []string{bindingClassBody}, StaticModifiers: []string{bindingStatic}, StaticToken: bindingStatic,
		},
	}
}
