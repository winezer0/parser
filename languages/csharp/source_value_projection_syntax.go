package csharp

import "github.com/winezer0/parser/pipeline"

// sourceProjectionSyntax declares fixed positional projections without expanding callable return slots.
func sourceProjectionSyntax() *pipeline.SourceProjectionSyntax {
	return &pipeline.SourceProjectionSyntax{Values: []string{sourceProjectionTupleExpression},
		Targets:         []string{sourceProjectionTupleExpression, sourceProjectionTuplePattern},
		Leaves:          []string{sourceProjectionIdentifier, operationSyntaxMemberAccessExpression, operationSyntaxElementAccessExpression},
		ElementWrappers: []string{operationArgument},
		Excluded:        []string{operationRef, operationOut, operationIn},
		Separator:       sourceProjectionSeparator}
}

const (
	sourceProjectionTupleExpression = "tuple_expression"
	sourceProjectionTuplePattern    = "tuple_pattern"
	sourceProjectionIdentifier      = "identifier"
	sourceProjectionSeparator       = ","
)
