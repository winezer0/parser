package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: operationSyntaxAttribute, AccessKind: basetypes.SourceAccessMember, BaseField: sourceAccessObject, SelectorField: operationSyntaxAttribute, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: operationSyntaxSubscript, AccessKind: basetypes.SourceAccessIndex, BaseField: operationArgumentValueField, SelectorField: operationSyntaxSubscript, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessInteger}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, sourceAccessArgument, sourceAccessIndexingSuffix}}}
}

const (
	sourceAccessObject                = "object"
	sourceAccessIdentifier            = "identifier"
	sourceAccessNavigationSuffix      = "navigation_suffix"
	sourceAccessInteger               = "integer"
	sourceAccessBracketedArgumentList = "bracketed_argument_list"
	sourceAccessArgument              = "argument"
	sourceAccessIndexingSuffix        = "indexing_suffix"
)
