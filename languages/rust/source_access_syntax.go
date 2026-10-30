package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: operationSyntaxFieldExpression, AccessKind: basetypes.SourceAccessMember, BaseField: operationValueField, SelectorField: sourceAccessField, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessFieldIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: operationSyntaxIndexExpression, AccessKind: basetypes.SourceAccessIndex, BaseField: "", SelectorField: "", BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessIntegerLiteral}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, sourceAccessArgument, sourceAccessIndexingSuffix}},
		{Kind: operationSyntaxUnaryExpression, AccessKind: basetypes.SourceAccessDereference, BaseField: "", BaseFirst: true, RequiredToken: sourceAccessDereferenceToken}}
}

const (
	sourceAccessField                 = "field"
	sourceAccessFieldIdentifier       = "field_identifier"
	sourceAccessNavigationSuffix      = "navigation_suffix"
	sourceAccessIntegerLiteral        = "integer_literal"
	sourceAccessBracketedArgumentList = "bracketed_argument_list"
	sourceAccessArgument              = "argument"
	sourceAccessIndexingSuffix        = "indexing_suffix"
	sourceAccessDereferenceToken      = "*"
)
