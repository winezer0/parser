package rust

import "github.com/winezer0/parser/pipeline"

// sourceProjectionSyntax declares fixed positional projections without expanding callable return slots.
func sourceProjectionSyntax() *pipeline.SourceProjectionSyntax {
	return &pipeline.SourceProjectionSyntax{Values: []string{sourceProjectionTupleExpression, sourceProjectionArrayExpression},
		Targets:         []string{sourceProjectionTuplePattern, sourceProjectionSlicePattern},
		Leaves:          []string{sourceProjectionIdentifier, operationSyntaxFieldExpression, operationSyntaxIndexExpression},
		ElementWrappers: []string{},
		Excluded:        []string{sourceProjectionRemainingFieldPattern, sourceProjectionRestPattern},
		Separator:       sourceProjectionSeparator}
}

const (
	sourceProjectionTupleExpression       = "tuple_expression"
	sourceProjectionArrayExpression       = "array_expression"
	sourceProjectionTuplePattern          = "tuple_pattern"
	sourceProjectionSlicePattern          = "slice_pattern"
	sourceProjectionIdentifier            = "identifier"
	sourceProjectionRemainingFieldPattern = "remaining_field_pattern"
	sourceProjectionRestPattern           = "rest_pattern"
	sourceProjectionSeparator             = ","
)
