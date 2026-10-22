package system

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
)

// ResolveBuiltinCall checks call shape before accepting a catalog identity.
// Shadowing is supplied by the caller that owns lexical or graph facts.
func ResolveBuiltinCall(target basetypes.ToNode, edge *basetypes.Edge, shadowed bool) ResolveDecision {
	if shadowed || edge != nil && (edge.Meta[basetypes.MetaImportShadowed] == true || edge.Meta[basetypes.MetaBuiltinShadowed] == true) {
		return ResolveDecision{Status: ResolveShadowed}
	}
	name := target.Name
	if target.Method != "" {
		name = target.Method
	}
	receiver := strings.TrimSpace(target.TypeName)
	member := receiver != "" && receiver != "*"
	if edge != nil && edge.Meta != nil {
		for _, key := range []string{basetypes.MetaReceiver, basetypes.MetaReceiverPath, basetypes.MetaReceiverType} {
			value, _ := edge.Meta[key].(string)
			member = member || strings.TrimSpace(value) != ""
		}
		if value, _ := edge.Meta[basetypes.MetaReceiverType].(string); value != "" {
			receiver = value
		}
	}
	if target.PkgName != "" && target.PkgName != "*" || name == "" {
		return ResolveDecision{Status: ResolveNotFound}
	}
	if target.NodeKind == basetypes.KindMethod && !member && (target.TypeName != "*" || target.Method == "") {
		return ResolveDecision{Status: ResolveNotFound}
	}
	kind := basetypes.KindFunction
	actual := target.ArgCount
	if edge != nil && edge.ArgCount != nil {
		actual = edge.ArgCount
	}
	if member {
		kind = basetypes.KindMethod
		if receiver == "" {
			receiver = "*"
		}
		if !builtin.AcceptsCall(target.Language, receiver+"."+name, kind, actual) {
			return ResolveDecision{Status: ResolveNotFound}
		}
	} else if !builtin.AcceptsCall(target.Language, name, kind, actual) {
		return ResolveDecision{Status: ResolveNotFound}
	}
	return ResolveDecision{Status: ResolveResolved, Result: ResolveResult{
		Name: name, Kind: kind, ReceiverType: receiver, Layer: basetypes.SystemLayerBuiltin, Evidence: EvidenceBuiltin,
	}}
}
