package cpp

import "github.com/winezer0/parser/tsitter"

const cppReferenceDeclaratorKind = "reference_declarator"
const cppParameterDeclaratorField = "declarator"

// cppReferenceParameter examines only the parameter's own declarator, excluding nested callable signatures.
func cppReferenceParameter(parameter *tsitter.Node) bool {
	for node := parameter.ChildByFieldName(cppParameterDeclaratorField); node != nil; node = node.ChildByFieldName(cppParameterDeclaratorField) {
		if node.Type() == cppReferenceDeclaratorKind {
			return true
		}
	}
	return false
}
