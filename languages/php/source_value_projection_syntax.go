package php

import "github.com/winezer0/parser/pipeline"

// sourceProjectionSyntax declares fixed positional projections without expanding callable return slots.
func sourceProjectionSyntax() *pipeline.SourceProjectionSyntax {
	return &pipeline.SourceProjectionSyntax{Values: []string{operationArrayCreation},
		Targets:         []string{sourceProjectionListLiteral},
		Leaves:          []string{sourceProjectionVariableName, operationSyntaxMemberAccessExpression, operationSyntaxSubscriptExpression},
		ElementWrappers: []string{operationArrayElement},
		Excluded:        []string{operationUnpacking, sourceProjectionByRef},
		Separator:       sourceProjectionSeparator}
}

const (
	sourceProjectionListLiteral  = "list_literal"
	sourceProjectionVariableName = "variable_name"
	sourceProjectionByRef        = "by_ref"
	sourceProjectionSeparator    = ","
)
