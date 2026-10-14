package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls emits call edges for delayed collection
// Implement the CallProcessor interface as a separate call stage.
func (h *CSharpHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[csharpHandlerContext](ctx, csharpCtxKey)
	if !ok {
		return
	}

	funcRanges := buildFuncRanges(em.Result)
	for _, c := range hc.calls {
		callerID := csharpOwnerIDAt(c.node, hc.functionBodies, funcRanges)
		if callerID == "" {
			continue
		}
		if h.emitCSharpReflectionCall(c, callerID, src, em) {
			continue
		}
		if c.isMember {
			var receiverNode *sitter.Node
			if c.node != nil {
				receiverNode, _ = csharpCallMemberParts(c.node.ChildByFieldName("function"))
			}
			recvType := resolveCSharpReceiverTypeFromText(c.receiver, receiverNode, src, callerID, em.Result, hc.tenv, hc.aliases)
			if recvType == "" && receiverNode == nil {
				recvType = hc.parameterTypes[callerID][c.receiver]
			}
			if recvType != "" {
				meta := map[string]any{}
				basetypes.StampReceiverTypeEvidence(meta, em.Result, recvType, basetypes.ReceiverEvidenceTyped)
				csharpStampImportAliasEvidence(meta, receiverNode, c.receiver, recvType, src)
				meta = returns.MergeReturnUsageMeta(meta, c.node, src, returns.CSharpReturnUsageSpec)
				methodID := findCSharpMethodNodeIDForArity(em.Result, recvType, c.name, c.argCount)
				if methodID != "" {
					toNode := basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: c.argCount}
					edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Meta: meta})
					em.Result.AddEdge(edge)
					continue
				}
				toNode := basetypes.ToNode{TypeName: recvType, Method: c.name, Language: basetypes.LanguageCSharp, NodeKind: basetypes.KindMethod, IsResolved: false}
				toNode.ArgCount = c.argCount
				edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Meta: meta})
				em.Result.AddEdge(edge)
				continue
			}
		}
		toNode := basetypes.ToNode{TypeName: "*", Method: c.name, Language: basetypes.LanguageCSharp, NodeKind: basetypes.KindMethod, IsResolved: false}
		toNode.ArgCount = c.argCount
		meta := returns.MergeReturnUsageMeta(nil, c.node, src, returns.CSharpReturnUsageSpec)
		if c.isMember && c.node != nil {
			if receiverNode, _ := csharpCallMemberParts(c.node.ChildByFieldName("function")); receiverNode != nil {
				csharpStampImportAliasEvidence(meta, receiverNode, c.receiver, "", src)
			}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Meta: meta})
		em.Result.AddEdge(edge)
	}
}
