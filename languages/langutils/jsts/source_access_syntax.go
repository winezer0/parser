package jsts

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// sourceAccessSyntax declares exact storage occurrence shapes without alias inference.
func sourceAccessSyntax() []pipeline.SourceAccessSyntax {
	return []pipeline.SourceAccessSyntax{{Kind: bindingMember, AccessKind: basetypes.SourceAccessMember, BaseField: bindingObject, SelectorField: sourceAccessProperty, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessPropertyIdentifier}, SelectorWrappers: []string{sourceAccessNavigationSuffix}},
		{Kind: sourceAccessSubscriptExpression, AccessKind: basetypes.SourceAccessIndex, BaseField: bindingObject, SelectorField: sourceAccessIndex, BaseFirst: true, SelectorLast: true, StaticSelectors: []string{sourceAccessNumber}, SelectorWrappers: []string{sourceAccessBracketedArgumentList, sourceAccessArgument, sourceAccessIndexingSuffix}}}
}

const (
	sourceAccessProperty              = "property"
	sourceAccessPropertyIdentifier    = "property_identifier"
	sourceAccessNavigationSuffix      = "navigation_suffix"
	sourceAccessSubscriptExpression   = "subscript_expression"
	sourceAccessIndex                 = "index"
	sourceAccessNumber                = "number"
	sourceAccessBracketedArgumentList = "bracketed_argument_list"
	sourceAccessArgument              = "argument"
	sourceAccessIndexingSuffix        = "indexing_suffix"
)
