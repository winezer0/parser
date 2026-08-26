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
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		edge.ResolutionState = basetypes.ResolutionUnresolved
		if c.isSelector {
			if recvType, evidence := h.resolveJavaCallReceiverType(c.receiver, c.callNode, src, hc.tenv, em.Result); recvType != "" {
				edge.Meta = map[string]any{}
				basetypes.StampReceiverTypeEvidence(edge.Meta, em.Result, recvType, evidence)
			}
		}
		langutils.StampReturnUsage(edge, c.returnUsage)
		em.Result.AddEdge(em.PrepareEdge(edge))

		if c.tempStartWorkflow != "" {
			startToNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: c.tempStartWorkflow, Language: basetypes.LanguageJava, IsResolved: false}
			startToNode.NodeKind = "workflow"
			startToNode.ArgCount = c.argCount

			meta := map[string]any{
				basetypes.MetaTemporalKind: "workflow",
				basetypes.MetaTemporalName: c.tempStartWorkflow,
			}
			startEdge := basetypes.MakeEdge(callerID, startToNode, basetypes.EdgeCalls, em.FilePath, c.line)
			startEdge.ResolutionState = basetypes.ResolutionUnresolved
			startEdge.Vias = []string{basetypes.ViaTemporalStart}
			startEdge.Meta = meta

			langutils.StampReturnUsage(startEdge, c.returnUsage)
			em.Result.AddEdge(em.PrepareEdge(startEdge))
		}
		if c.tempSignalKind != "" && hc.tenv[c.receiver] == "WorkflowStub" {
			via := basetypes.ViaTemporalSignalSend
			if c.tempSignalKind == "query" {
				via = basetypes.ViaTemporalQueryCall
			}
			signalToNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.name, PkgName: "*", Language: basetypes.LanguageJava, IsResolved: false}
			signalToNode.Name = c.name
			signalToNode.ArgCount = c.argCount
			signalEdge := basetypes.MakeEdge(callerID, signalToNode, basetypes.EdgeCalls, em.FilePath, c.line)
			signalEdge.ResolutionState = basetypes.ResolutionUnresolved
			signalEdge.Vias = []string{via}
			signalEdge.Meta = map[string]any{basetypes.MetaTemporalKind: c.tempSignalKind, basetypes.MetaTemporalName: c.tempSignalName}
			langutils.StampReturnUsage(signalEdge, c.returnUsage)
			em.Result.AddEdge(em.PrepareEdge(signalEdge))
		}
	}
}
