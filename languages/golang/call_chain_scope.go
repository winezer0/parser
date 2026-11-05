package golang

import "strings"

// goLexicalChainTypes prevents another callable's same-spelling local from typing a receiver chain.
func goLexicalChainTypes(call goDeferredCall, state *goQueryState, base typeEnv) typeEnv {
	root := strings.SplitN(stripGoChainArguments(call.receiver), ".", 2)[0]
	boundType, bound := lookupGoTypeBinding(state.lexical, state.localTypes, call.callNode, root)
	if !bound {
		return base
	}
	result := make(typeEnv, len(base)+1)
	for name, value := range base {
		result[name] = value
	}
	result[root] = boundType
	return result
}
