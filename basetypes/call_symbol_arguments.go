package basetypes

import "strings"

const MetaCallSymbolArguments = "call_symbol_arguments"
const MetaCallSymbolLexicalStates = "call_symbol_lexical_states"

// CallArgumentSymbol returns a source spelling, not a resolved constant identity.
func CallArgumentSymbol(meta map[string]any, position int) (string, bool) {
	value, ok := callArgumentSyntax(meta[MetaCallSymbolArguments], position)
	if !ok || len(value) > 256 || strings.TrimSpace(value) != value || strings.ContainsAny(value, ": \t\r\n") {
		return "", false
	}
	return value, true
}

// CallArgumentSymbolLexicalState reports file-local binding evidence only.
func CallArgumentSymbolLexicalState(meta map[string]any, position int) (string, bool) {
	if _, ok := CallArgumentSymbol(meta, position); !ok {
		return "", false
	}
	state, ok := callArgumentSyntax(meta[MetaCallSymbolLexicalStates], position)
	if !ok {
		return "", false
	}
	switch state {
	case LexicalBound, LexicalAbsent, LexicalUnknown, LexicalUninitialized:
		return state, true
	default:
		return "", false
	}
}
