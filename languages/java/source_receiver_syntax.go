package java

import "github.com/winezer0/parser/pipeline"

// sourceReceiverSyntax identifies real instance receiver uses without creating formal parameters.
func sourceReceiverSyntax() *pipeline.SourceReceiverSyntax {
	return &pipeline.SourceReceiverSyntax{Kinds: []string{sourceReceiverThis}, Owners: []string{operationCallableKind0, operationCallableKind1}, Barriers: []string{operationSyntaxLambdaExpression}, OwnerParents: []string{operationSyntaxClassBody}, StaticModifiers: []string{sourceReceiverModifiers}, StaticToken: sourceReceiverStatic, QualifiedParents: []string{operationSyntaxFieldAccess}, ObjectField: sourceAccessObject}
}

const (
	sourceReceiverThis      = "this"
	sourceReceiverModifiers = "modifiers"
	sourceReceiverStatic    = "static"
)
