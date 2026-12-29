package parserowned

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/system"
)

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
		name:  "system_type",
		match: isBuiltinTypeEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			return m.parserOwnedTypeNodeID(tn)
		},
	},
	{
		name:  "system_constructor",
		match: isBuiltinConstructorEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			tn.NodeKind = basetypes.KindType
			return m.parserOwnedTypeNodeID(tn)
		},
	},
	{
		name: "resolved_system_function",
		match: func(edge *basetypes.Edge, tn basetypes.ToNode, _ string) bool {
			return edge != nil && isCallContextEdge(edge.Kind) && tn.SystemLayer == basetypes.SystemLayerStdlib &&
				(tn.NodeKind == basetypes.KindFunction || tn.NodeKind == basetypes.KindMethod) && validatedSystemEndpoint(tn, basetypes.SystemEnvironmentFromMeta(edge.Meta))
		},
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			return m.parserOwnedFunctionNodeID(tn)
		},
	},
	{
		name:  "system_function",
		match: isBuiltinFunctionEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, tn basetypes.ToNode) string {
			return m.parserOwnedFunctionNodeID(tn)
		},
	},
	{
		name:  "go_query_get",
		match: isGoQueryGetEndpoint,
		build: func(m *parserOwnedNodeMaterializer, _ *basetypes.Edge, _ basetypes.ToNode) string {
			if symbol, ok := lookupGoQueryGetSymbol(); ok {
				return m.knownStdSymbolNodeID(symbol)
			}
			return ""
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
}

func validatedSystemEndpoint(tn basetypes.ToNode, environment basetypes.SystemEnvironment) bool {
	decision := system.ValidateIdentity(system.SymbolIdentity{
		Language: tn.Language, Layer: tn.SystemLayer, Package: tn.PkgName,
		Receiver: tn.TypeName, Name: nonEmptyString(tn.Method, tn.Name), Kind: tn.NodeKind, Environment: environment,
	})
	if decision.Resolved() {
		return true
	}
	if tn.NodeKind != basetypes.KindMethod {
		return false
	}
	decision = system.ValidateIdentity(system.SymbolIdentity{
		Language: tn.Language, Layer: tn.SystemLayer, Package: tn.PkgName,
		Name: nonEmptyString(tn.Method, tn.Name), Kind: basetypes.KindFunction, Environment: environment,
	})
	return decision.Resolved()
}
