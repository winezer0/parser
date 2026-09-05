package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessCalls emits deferred call edges
// Implements CallProcessor interface, scheduled by Pipeline after ExtractNodes completes
// Handles: regular call edges, Temporal invoker calls, Temporal signal/query calls
func (h *JavaHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey)
	if !ok {
		return
	}
	for _, c := range hc.calls {
		callerID := findEnclosingFunc(hc.funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if h.emitJavaReflectionTypeLookup(c, callerID, src, em) {
			continue
		}
		if h.emitJavaReflectionCall(c, callerID, src, em) {
			continue
		}
		if h.emitJavaTemporalInvoker(c, callerID, hc.tenv, hc.valueFields, src, em) {
			continue
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.name, PkgName: "*", Language: basetypes.LanguageJava, IsResolved: false}
		toNode.Name = c.name
		toNode.ArgCount = c.argCount
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

		if c.isSelector {
			if recvType, evidence := h.resolveJavaCallReceiverType(c.receiver, c.callNode, src, hc.tenv, em.Result); recvType != "" {
				edge.Meta = map[string]any{}
				basetypes.StampReceiverTypeEvidence(edge.Meta, em.Result, recvType, evidence)
			}
		}
		langutils.StampReturnUsage(edge, c.returnUsage)
		em.Result.AddEdge(edge)

		if c.tempStartWorkflow != "" {
			startToNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: c.tempStartWorkflow, Language: basetypes.LanguageJava, IsResolved: false}
			startToNode.NodeKind = "workflow"
			startToNode.ArgCount = c.argCount

			meta := map[string]any{
				basetypes.MetaTemporalKind: "workflow",
				basetypes.MetaTemporalName: c.tempStartWorkflow,
			}
			startEdge := em.Edge(tsemitter.EdgeSpec{
				From: callerID, To: startToNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode,
				Vias: []string{basetypes.ViaTemporalStart}, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

			langutils.StampReturnUsage(startEdge, c.returnUsage)
			em.Result.AddEdge(startEdge)
		}
		if c.tempSignalKind != "" && hc.tenv[c.receiver] == "WorkflowStub" {
			via := basetypes.ViaTemporalSignalSend
			if c.tempSignalKind == "query" {
				via = basetypes.ViaTemporalQueryCall
			}
			signalToNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.name, PkgName: "*", Language: basetypes.LanguageJava, IsResolved: false}
			signalToNode.Name = c.name
			signalToNode.ArgCount = c.argCount
			signalEdge := em.Edge(tsemitter.EdgeSpec{
				From: callerID, To: signalToNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode,
				Vias: []string{via}, Meta: map[string]any{basetypes.MetaTemporalKind: c.tempSignalKind, basetypes.MetaTemporalName: c.tempSignalName}, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

			langutils.StampReturnUsage(signalEdge, c.returnUsage)
			em.Result.AddEdge(signalEdge)
		}
	}
}
