package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: operationSyntaxMemberAccessExpression, AccessKind: basetypes.SourceAccessMember, BaseField: sourceAccessObject, SelectorField: operationNameField, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{operationNameField}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: operationSyntaxSubscriptExpression, AccessKind: basetypes.SourceAccessIndex, BaseField: "", SelectorField: "", BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessInteger}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, operationArgument, sourceAccessIndexingSuffix}}}
}

const (
	sourceAccessObject                = "object"
	sourceAccessNavigationSuffix      = "navigation_suffix"
	sourceAccessInteger               = "integer"
	sourceAccessBracketedArgumentList = "bracketed_argument_list"
	sourceAccessIndexingSuffix        = "indexing_suffix"
)
