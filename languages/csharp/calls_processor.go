package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

// ProcessCalls emits calls using the same lexical authority as reads and value flow.
func (h *CSharpHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[csharpHandlerContext](ctx, csharpCtxKey)
	if !ok {
		return
	}
	ranges := buildFuncRanges(em.Result)
	for _, call := range hc.calls {
		owner := csharpOwnerIDAt(call.node, hc.functionBodies, ranges)
		if owner == "" {
			continue
		}
		expressions := hc.expressions.forCaller(owner)
		if call.isMember && call.name == csharpReflectionInvokeName {
			target, _, _ := expressions.callTarget(call)
			proof := dynamicdispatch.SourceCallEvidence{TargetID: target.ID, SourceFile: em.FilePath}
			if !dynamicdispatch.PreferSourceCall(em.Result, proof) && h.emitCSharpReflectionCall(call, owner, src, em) {
				continue
			}
		}
		expressions.emitCall(call, em)
	}
}

// callTarget retains unresolved syntax while restricting definite graph selection.
func (context csharpExpressionContext) callTarget(call csharpDeferredCall) (basetypes.ToNode, *tsitter.Node, string) {
	var site *tsitter.Node
	if call.node != nil {
		site = call.node.ChildByFieldName("function")
	}
	receiverType := ""
	selected := ""
	if call.isMember {
		site, _ = csharpCallMemberParts(site)
		receiverType = context.valueType(site)
	} else {
		lookup := context.lookup(site, call.name, "")
		if lookup.State == basetypes.LexicalBound && lookup.Binding.Kind == basetypes.LexicalFunction {
			receiverType = csharpCallerReceiverType(context.callerID, context.result)
			selected = context.selectedCallableID(lookup.Binding, call.argCount)
		}
	}
	target := basetypes.ToNode{TypeName: "*", Method: call.name, Language: basetypes.LanguageCSharp, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: call.argCount}
	if call.isMember && receiverType == "" {
		target.TypeName = call.receiver
	}
	if receiverType != "" {
		target.TypeName = receiverType
		if call.isMember {
			selected = findCSharpMethodNodeIDForArity(context.result, receiverType, call.name, call.argCount)
		}
	}
	if selected != "" {
		target = basetypes.ToNode{ID: selected, IsResolved: true, ArgCount: call.argCount}
	}
	return target, site, receiverType
}

// emitCall stamps exact name identity and typed receiver evidence for later resolution.
func (context csharpExpressionContext) emitCall(call csharpDeferredCall, em *tsemitter.NodeEmitter) {
	target, site, receiverType := context.callTarget(call)
	meta := returns.MergeReturnUsageMeta(map[string]any{}, call.node, context.src, returns.CSharpReturnUsageSpec)
	if path := context.catalogReceiver(call, site); path != "" {
		meta[basetypes.MetaImportPath] = path
		receiverType = call.receiver
	}
	if receiverType != "" {
		basetypes.StampReceiverTypeEvidence(meta, context.result, receiverType, basetypes.ReceiverEvidenceTyped)
	}
	name := call.name
	if call.isMember {
		site = csharpReceiverBindingSite(site)
		name = ""
		if site != nil {
			name = site.Content(context.src)
		}
		context.stampAliasEvidence(meta, site, name)
	}
	context.stampLexicalEvidence(meta, site, name)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: context.callerID, To: target, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta}))
}

// csharpReceiverBindingSite selects a base value reference, never a dotted spelling.
func csharpReceiverBindingSite(site *tsitter.Node) *tsitter.Node {
	for site != nil {
		switch site.Type() {
		case "identifier", "this", "base":
			return site
		case "member_access_expression":
			site = site.ChildByFieldName("expression")
		case "parenthesized_expression", "await_expression":
			site = site.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}
