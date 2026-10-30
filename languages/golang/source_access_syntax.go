package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: operationSyntaxSelectorExpression, AccessKind: basetypes.SourceAccessMember, BaseField: operationSyntaxOperandField, SelectorField: sourceAccessField, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessFieldIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: operationSyntaxIndexExpression, AccessKind: basetypes.SourceAccessIndex, BaseField: operationSyntaxOperandField, SelectorField: sourceAccessIndex, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessIntLiteral}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, sourceAccessArgument, sourceAccessIndexingSuffix}},
		{Kind: operationSyntaxUnaryExpression, AccessKind: basetypes.SourceAccessDereference, BaseField: operationSyntaxOperandField, BaseFirst: true, RequiredToken: sourceAccessDereferenceToken}}
}

const (
	sourceAccessField                 = "field"
	sourceAccessFieldIdentifier       = "field_identifier"
	sourceAccessNavigationSuffix      = "navigation_suffix"
	sourceAccessIndex                 = "index"
	sourceAccessIntLiteral            = "int_literal"
	sourceAccessBracketedArgumentList = "bracketed_argument_list"
	sourceAccessArgument              = "argument"
	sourceAccessIndexingSuffix        = "indexing_suffix"
	sourceAccessDereferenceToken      = "*"
)
