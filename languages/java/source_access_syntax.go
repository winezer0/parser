package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: operationSyntaxFieldAccess, AccessKind: basetypes.SourceAccessMember, BaseField: sourceAccessObject, SelectorField: sourceAccessField, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: operationSyntaxArrayAccess, AccessKind: basetypes.SourceAccessIndex, BaseField: sourceAccessArray, SelectorField: sourceAccessIndex, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessDecimalIntegerLiteral}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, sourceAccessArgument, sourceAccessIndexingSuffix}}}
}

const (
	sourceAccessObject                = "object"
	sourceAccessField                 = "field"
	sourceAccessIdentifier            = "identifier"
	sourceAccessNavigationSuffix      = "navigation_suffix"
	sourceAccessArray                 = "array"
	sourceAccessIndex                 = "index"
	sourceAccessDecimalIntegerLiteral = "decimal_integer_literal"
	sourceAccessBracketedArgumentList = "bracketed_argument_list"
	sourceAccessArgument              = "argument"
	sourceAccessIndexingSuffix        = "indexing_suffix"
)
