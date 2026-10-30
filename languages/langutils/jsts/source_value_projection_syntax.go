package jsts

import "github.com/winezer0/parser/pipeline"

// sourceProjectionSyntax declares fixed positional projections without expanding callable return slots.
func sourceProjectionSyntax() *pipeline.SourceProjectionSyntax {
	return &pipeline.SourceProjectionSyntax{Values: []string{bindingArray},
		Targets:         []string{sourceProjectionArrayPattern},
		Leaves:          []string{sourceProjectionIdentifier, bindingMember, sourceProjectionSubscriptExpression},
		ElementWrappers: []string{},
		Excluded:        []string{bindingSpread, sourceProjectionRestPattern, sourceProjectionAssignmentPattern},
		Separator:       bindingComma}
}

const (
	sourceProjectionArrayPattern        = "array_pattern"
	sourceProjectionIdentifier          = "identifier"
	sourceProjectionSubscriptExpression = "subscript_expression"
	sourceProjectionRestPattern         = "rest_pattern"
	sourceProjectionAssignmentPattern   = "assignment_pattern"
)
