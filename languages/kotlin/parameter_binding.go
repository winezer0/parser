package kotlin

import sitter "github.com/winezer0/parser/tsitter"

const (
	ktParameterModifiers = "parameter_modifiers"
	ktParameterModifier  = "parameter_modifier"
	ktVarargToken        = "vararg"
)

// kotlinParameterIsVariadic shares exact modifier classification between arity and parameter facts.
func kotlinParameterIsVariadic(parameters *sitter.Node, index int) bool {
	if kotlinHasVarargModifier(parameters.NamedChild(index)) {
		return true
	}
	return index > 0 && parameters.NamedChild(index-1).Type() == ktParameterModifiers && kotlinHasVarargModifier(parameters.NamedChild(index-1))
}

// kotlinHasVarargModifier walks only declaration modifier syntax, never annotation expressions or types.
func kotlinHasVarargModifier(node *sitter.Node) bool {
	for index := uint32(0); node != nil && index < node.ChildCount(); index++ {
		child := node.Child(int(index))
		if child.Type() == ktVarargToken {
			return true
		}
		if (child.Type() == ktParameterModifiers || child.Type() == ktParameterModifier) && kotlinHasVarargModifier(child) {
			return true
		}
	}
	return false
}
