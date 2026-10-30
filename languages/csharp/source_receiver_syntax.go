package csharp

import "github.com/winezer0/parser/pipeline"

// sourceReceiverSyntax identifies real instance receiver uses without creating formal parameters.
func sourceReceiverSyntax() *pipeline.SourceReceiverSyntax {
	return &pipeline.SourceReceiverSyntax{Kinds: []string{sourceReceiverThis}, Owners: []string{operationCallableKind0, operationCallableKind1}, Barriers: []string{operationSyntaxLambdaExpression, operationSyntaxAnonymousMethodExpression, operationCallableKind2}, OwnerParents: []string{sourceReceiverDeclarationList}, StaticModifiers: []string{sourceReceiverModifier}, StaticToken: sourceReceiverStatic}
}

const (
	sourceReceiverThis            = "this"
	sourceReceiverDeclarationList = "declaration_list"
	sourceReceiverModifier        = "modifier"
	sourceReceiverStatic          = "static"
)
