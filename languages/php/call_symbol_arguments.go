package php

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// stampPhpSymbolArguments records only the spelling of a simple source name.
func stampPhpSymbolArguments(meta map[string]any, call *tsitter.Node, src []byte, context *phpExpressionContext) {
	if meta == nil {
		return
	}
	args, ok := phpPositionalArgumentValues(call)
	if !ok {
		return
	}
	var symbols, states []string
	for i, value := range args {
		if value.Type() != "name" {
			continue
		}
		name := value.Content(src)
		if name != "" && len(name) <= 256 {
			prefix := strconv.Itoa(basetypes.ParameterIndexFromZeroBased(i)) + ":"
			symbols = append(symbols, prefix+name)
			lookup := context.lookup(name, basetypes.LexicalNamespaceConstant, value)
			state := lookup.State
			if lookup.Dynamic || lookup.Deferred || lookup.BoundaryKind != "" {
				state = basetypes.LexicalUnknown
			}
			switch state {
			case basetypes.LexicalBound, basetypes.LexicalAbsent, basetypes.LexicalUnknown, basetypes.LexicalUninitialized:
			default:
				state = basetypes.LexicalUnknown
			}
			states = append(states, prefix+state)
		}
	}
	if len(symbols) > 0 {
		meta[basetypes.MetaCallSymbolArguments] = symbols
		meta[basetypes.MetaCallSymbolLexicalStates] = states
	}
}
