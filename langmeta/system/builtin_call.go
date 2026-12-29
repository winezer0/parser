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
	if IsLanguageConstructCall(target, edge) {
		name = strings.ToLower(name)
	}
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
	if edge != nil && !member {
		state, _ := edge.Meta[basetypes.MetaLexicalState].(string)
		if state != "" && state != basetypes.LexicalAbsent && !IsLanguageConstructCall(target, edge) {
			return ResolveDecision{Status: ResolveShadowed}
		}
	}
	if target.PkgName != "" && target.PkgName != "*" || name == "" {
		return ResolveDecision{Status: ResolveNotFound}
	}
	if edge != nil && member {
		if imported, _ := edge.Meta[basetypes.MetaImportPath].(string); strings.TrimSpace(imported) != "" {
			return ResolveDecision{Status: ResolveNotFound}
		}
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
	if !CallableAvailable(SymbolIdentity{Language: target.Language, Layer: basetypes.SystemLayerBuiltin, Receiver: receiver, Name: name, Kind: kind, Environment: basetypes.SystemEnvironmentFromMeta(edgeMeta(edge))}) {
		return ResolveDecision{Status: ResolveRuntimeMismatch}
	}
	return ResolveDecision{Status: ResolveResolved, Result: ResolveResult{
		Name: name, Kind: kind, ReceiverType: receiver, Layer: basetypes.SystemLayerBuiltin, Evidence: EvidenceBuiltin,
	}}
}

// IsLanguageConstructCall identifies bare PHP constructs that cannot be shadowed by included functions.
func IsLanguageConstructCall(target basetypes.ToNode, edge *basetypes.Edge) bool {
	if target.Language != basetypes.LanguagePHP || target.NodeKind != basetypes.KindFunction || target.Method != "" || target.TypeName != "" || target.PkgName != "" {
		return false
	}
	name := strings.ToLower(target.Name)
	if name != "isset" && name != "empty" || target.QualName != "" && !strings.EqualFold(target.QualName, target.Name) {
		return false
	}
	if edge != nil {
		if edge.Kind != basetypes.EdgeCalls {
			return false
		}
		for _, key := range []string{basetypes.MetaReceiver, basetypes.MetaReceiverPath, basetypes.MetaReceiverType, basetypes.MetaLookupQualifiedName} {
			if value, _ := edge.Meta[key].(string); value != "" {
				return false
			}
		}
	}
	return true
}
