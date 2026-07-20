package langutils

import "github.com/winezer0/parser/basetypes"

type parserOwnedRule struct {
	name  string
	match func(edge *basetypes.Edge, tn basetypes.ToNode, fallbackLang string) bool
	build func(m *parserOwnedNodeMaterializer, edge *basetypes.Edge, tn basetypes.ToNode) string
}

var parserOwnedRules = []parserOwnedRule{
	{
		name: "constant",
		match: func(_ *basetypes.Edge, tn basetypes.ToNode, _ string) bool {
			return tn.NodeKind == basetypes.KindConstant
		},
		build: func(m *parserOwnedNodeMaterializer, edge *basetypes.Edge, tn basetypes.ToNode) string {
			return m.constantNodeID(edge, tn)
		},
	},
	{
		name:  "builtin_type",
		match: isBuiltinTypeEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			return m.builtinTypeNodeID(tn)
		},
	},
	{
		name:  "builtin_constructor",
		match: isBuiltinConstructorEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			tn.NodeKind = basetypes.KindType
			return m.builtinTypeNodeID(tn)
		},
	},
	{
		name:  "builtin_function",
		match: isBuiltinFunctionEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			return m.builtinFunctionNodeID(tn)
		},
	},
	{
		name:  "go_query_get",
		match: isGoQueryGetEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, _ basetypes.ToNode) string {
			return m.knownStdSymbolNodeID(goQueryGetSymbol)
		},
	},
	{
		name:  "known_std_symbol",
		match: isKnownStdSymbolEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			if sym, ok := lookupKnownStdSymbol(tn); ok {
				return m.knownStdSymbolNodeID(sym)
			}
			return m.stdPackageSymbolNodeID(tn)
		},
	},
	{
		name:  "std_package_symbol",
		match: isStdPackageSymbolEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			return m.stdPackageSymbolNodeID(tn)
		},
	},
}
