package cpp

import "github.com/winezer0/parser/pipeline"

// sourceReceiverSyntax identifies real instance receiver uses without creating formal parameters.
func sourceReceiverSyntax() *pipeline.SourceReceiverSyntax {
	return &pipeline.SourceReceiverSyntax{Kinds: []string{sourceReceiverThis}, Owners: []string{operationCallableKind0}, Barriers: []string{operationSyntaxLambdaExpression}, OwnerParents: []string{sourceReceiverFieldDeclarationList}, StaticModifiers: []string{sourceReceiverStorageClassSpecifier}, StaticToken: sourceReceiverStatic}
}

const (
	sourceReceiverThis                  = "this"
	sourceReceiverFieldDeclarationList  = "field_declaration_list"
	sourceReceiverStorageClassSpecifier = "storage_class_specifier"
	sourceReceiverStatic                = "static"
)
