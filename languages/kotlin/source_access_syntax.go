package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: operationSyntaxNavigationExpression, AccessKind: basetypes.SourceAccessMember, BaseField: "", SelectorField: "", BaseFirst: true, SelectorLast: true, StaticSelectors: []string{operationIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: operationSyntaxIndexingExpression, AccessKind: basetypes.SourceAccessIndex, BaseField: "", SelectorField: "", BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessIntegerLiteral}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, sourceAccessArgument, sourceAccessIndexingSuffix}},
		{Kind: sourceAccessDirectlyAssignableExpression, AccessKind: basetypes.SourceAccessMember, BaseFirst: true, SelectorLast: true, RequiredToken: sourceAccessNavigationSuffix, StaticSelectors: []string{operationIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: sourceAccessDirectlyAssignableExpression, AccessKind: basetypes.SourceAccessIndex, BaseFirst: true, SelectorLast: true, RequiredToken: sourceAccessIndexingSuffix, StaticSelectors: []string{sourceAccessIntegerLiteral}, SelectorWrappers: []string{sourceAccessIndexingSuffix}}}
}

const (
	sourceAccessNavigationSuffix             = "navigation_suffix"
	sourceAccessIntegerLiteral               = "integer_literal"
	sourceAccessBracketedArgumentList        = "bracketed_argument_list"
	sourceAccessArgument                     = "argument"
	sourceAccessIndexingSuffix               = "indexing_suffix"
	sourceAccessDirectlyAssignableExpression = "directly_assignable_expression"
)
