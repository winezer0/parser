package typescript

import "github.com/winezer0/parser/tsitter"

const (
	sourceTypedAsExpression        = "as_expression"
	sourceTypedSatisfiesExpression = "satisfies_expression"
	sourceTypedAssertion           = "type_assertion"
	sourceTypedNonNull             = "non_null_expression"
)

// sourceTypedValue unwraps only erased type syntax, retaining the executable expression's original identity.
func sourceTypedValue(node *tsitter.Node) *tsitter.Node {
	if node == nil || node.NamedChildCount() == 0 {
		return node
	}
	switch node.Type() {
	case sourceTypedAsExpression, sourceTypedSatisfiesExpression, sourceTypedNonNull:
		return node.NamedChild(0)
	case sourceTypedAssertion:
		if node.NamedChildCount() == 2 {
			return node.NamedChild(1)
		}
	}
	return node
}
