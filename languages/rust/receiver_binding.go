package rust

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// rustMethodReceiverBinding distinguishes associated functions from methods with an explicit self declaration.
func rustMethodReceiverBinding(declaration *sitter.Node) string {
	parameters := declaration.ChildByFieldName("parameters")
	for index := uint32(0); parameters != nil && index < parameters.NamedChildCount(); index++ {
		if rustIsReceiverParameter(parameters.NamedChild(int(index))) {
			return basetypes.CallReceiverBound
		}
	}
	return basetypes.CallReceiverNone
}

// rustIsReceiverParameter includes both shorthand self and an explicitly typed self pattern.
func rustIsReceiverParameter(parameter *sitter.Node) bool {
	token := rustParameterToken(parameter)
	return token != nil && token.Type() == rustSelfToken
}
