package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: operationSyntaxMemberAccessExpression, AccessKind: basetypes.SourceAccessMember, BaseField: sourceAccessExpression, SelectorField: operationNameField, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: operationSyntaxElementAccessExpression, AccessKind: basetypes.SourceAccessIndex, BaseField: sourceAccessExpression, SelectorField: sourceAccessSubscript, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessIntegerLiteral}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, operationArgument, sourceAccessIndexingSuffix}}}
}

const (
	sourceAccessExpression            = "expression"
	sourceAccessIdentifier            = "identifier"
	sourceAccessNavigationSuffix      = "navigation_suffix"
	sourceAccessSubscript             = "subscript"
	sourceAccessIntegerLiteral        = "integer_literal"
	sourceAccessBracketedArgumentList = "bracketed_argument_list"
	sourceAccessIndexingSuffix        = "indexing_suffix"
)
