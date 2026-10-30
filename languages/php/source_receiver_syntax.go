package php

import "github.com/winezer0/parser/pipeline"

// sourceReceiverSyntax identifies real instance receiver uses without creating formal parameters.
func sourceReceiverSyntax() *pipeline.SourceReceiverSyntax {
	return &pipeline.SourceReceiverSyntax{Kinds: []string{sourceProjectionVariableName}, Owners: []string{operationCallableKind1}, Barriers: []string{operationCallableKind0, operationSyntaxAnonymousFunction, operationSyntaxArrowFunction}, OwnerParents: []string{sourceReceiverDeclarationList}, StaticModifiers: []string{sourceReceiverStaticModifier}, StaticToken: sourceReceiverStatic, Text: sourceReceiverThis}
}

const (
	sourceReceiverDeclarationList = "declaration_list"
	sourceReceiverStaticModifier  = "static_modifier"
	sourceReceiverStatic          = "static"
	sourceReceiverThis            = "$this"
)
