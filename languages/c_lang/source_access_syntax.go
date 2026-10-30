package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: operationSyntaxFieldExpression, AccessKind: basetypes.SourceAccessMember, BaseField: sourceAccessArgument, SelectorField: sourceAccessField, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessFieldIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: operationSyntaxSubscriptExpression, AccessKind: basetypes.SourceAccessIndex, BaseField: sourceAccessArgument, SelectorField: sourceAccessIndex, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessNumberLiteral}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, sourceAccessArgument, sourceAccessIndexingSuffix}},
		{Kind: sourceAccessPointerExpression, AccessKind: basetypes.SourceAccessDereference, BaseField: sourceAccessArgument, BaseFirst: true, RequiredToken: sourceAccessDereferenceToken}}
}

const (
	sourceAccessArgument              = "argument"
	sourceAccessField                 = "field"
	sourceAccessFieldIdentifier       = "field_identifier"
	sourceAccessNavigationSuffix      = "navigation_suffix"
	sourceAccessIndex                 = "index"
	sourceAccessNumberLiteral         = "number_literal"
	sourceAccessBracketedArgumentList = "bracketed_argument_list"
	sourceAccessIndexingSuffix        = "indexing_suffix"
	sourceAccessPointerExpression     = "pointer_expression"
	sourceAccessDereferenceToken      = "*"
)
