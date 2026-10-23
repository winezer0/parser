package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/system"
	"github.com/winezer0/parser/tsitter"
)

// catalogReceiver proves one namespace-import candidate without changing the receiver's lexical state.
func (context csharpExpressionContext) catalogReceiver(call csharpDeferredCall, site *tsitter.Node) string {
	if !call.isMember || site == nil || site.Type() != "identifier" || context.result == nil || context.result.LexicalSnapshot == nil || !context.result.LexicalSnapshot.Complete {
		return ""
	}
	for _, node := range context.result.Nodes {
		if (node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface) && node.Name == call.receiver {
			return ""
		}
	}
	query, ok := context.result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	if !ok {
		return ""
	}
	decision := system.ResolveNamespaceReceiver(query, context.result.LexicalSnapshot.Bindings, system.NamespaceReceiverRequest{Language: basetypes.LanguageCSharp, Receiver: call.receiver, Method: call.name, Position: csharpSourcePosition(site)})
	if !decision.Resolved() {
		return ""
	}
	return decision.Result.PackagePath
}
