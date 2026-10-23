package system

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
)

// NamespaceReceiverRequest identifies a receiver token and its member at one source position.
type NamespaceReceiverRequest struct {
	Language string
	Receiver string
	Method   string
	Position basetypes.LexicalPosition
}

// ResolveNamespaceReceiver proves a unique C# namespace-import catalog member without inventing a type binding.
func ResolveNamespaceReceiver(query basetypes.LexicalNamespaceQuery, facts []basetypes.LexicalBindingFact, request NamespaceReceiverRequest) ResolveDecision {
	if query == nil || request.Language != basetypes.LanguageCSharp || request.Receiver == "" {
		return ResolveDecision{Status: ResolveNotFound}
	}
	for _, namespace := range []string{"", basetypes.LexicalNamespaceType} {
		selected := query.LookupNamespace(request.Receiver, namespace, request.Position)
		if selected.State != basetypes.LexicalUnknown || selected.Dynamic || selected.BoundaryKind != basetypes.LexicalBlock || selected.Binding.Name != "" {
			return ResolveDecision{Status: ResolveShadowed}
		}
	}
	path := ""
	for _, fact := range facts {
		if fact.Namespace != basetypes.LexicalNamespaceType || fact.Kind != basetypes.LexicalImport {
			continue
		}
		selected := query.LookupNamespace(fact.Name, fact.Namespace, request.Position)
		if selected.State != basetypes.LexicalBound || selected.Binding.Declaration != fact.Declaration {
			continue
		}
		binding := selected.Binding
		if path != "" || binding.Name != binding.TypeName {
			return ResolveDecision{Status: ResolveAmbiguous}
		}
		path = binding.TypeName
	}
	method, ok := stdlib.LookupReceiverMethod(request.Language, path, request.Receiver, request.Method)
	if !ok {
		return ResolveDecision{Status: ResolveNotFound}
	}
	return ResolveDecision{Status: ResolveResolved, Result: methodResult(method, EvidenceImport)}
}
