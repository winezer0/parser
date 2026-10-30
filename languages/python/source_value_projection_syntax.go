package python

import "github.com/winezer0/parser/pipeline"

// sourceProjectionSyntax declares fixed positional projections without expanding callable return slots.
func sourceProjectionSyntax() *pipeline.SourceProjectionSyntax {
	return &pipeline.SourceProjectionSyntax{Values: []string{operationTuple, operationList, sourceProjectionExpressionList},
		Targets:         []string{sourceProjectionPatternList, sourceProjectionTuplePattern, sourceProjectionListPattern},
		Leaves:          []string{sourceProjectionIdentifier, operationSyntaxAttribute, operationSyntaxSubscript},
		ElementWrappers: []string{},
		Excluded:        []string{operationListSplat, operationDictionarySplat, sourceProjectionListSplatPattern},
		Separator:       sourceProjectionSeparator}
}

const (
	sourceProjectionExpressionList   = "expression_list"
	sourceProjectionPatternList      = "pattern_list"
	sourceProjectionTuplePattern     = "tuple_pattern"
	sourceProjectionListPattern      = "list_pattern"
	sourceProjectionIdentifier       = "identifier"
	sourceProjectionListSplatPattern = "list_splat_pattern"
	sourceProjectionSeparator        = ","
)
