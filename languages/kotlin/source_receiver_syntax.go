package kotlin

import "github.com/winezer0/parser/pipeline"

// sourceReceiverSyntax identifies real instance receiver uses without creating formal parameters.
func sourceReceiverSyntax() *pipeline.SourceReceiverSyntax {
	return &pipeline.SourceReceiverSyntax{Kinds: []string{sourceReceiverThisExpression}, Text: sourceReceiverThis, Owners: []string{operationCallableKind0}, Barriers: []string{operationSyntaxLambdaLiteral, operationCallableKind3, operationCallableKind1}, OwnerParents: []string{sourceReceiverClassBody}, StaticModifiers: []string{}, StaticToken: sourceReceiverStatic, ReceiverField: sourceReceiverReceiver}
}

const (
	sourceReceiverThis           = "this"
	sourceReceiverThisExpression = "this_expression"
	sourceReceiverClassBody      = "class_body"
	sourceReceiverStatic         = "static"
	sourceReceiverReceiver       = "receiver"
)
