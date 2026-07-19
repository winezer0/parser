package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// ProcessCalls 发射延迟采集的调用边
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
// 处理：普通调用边、Temporal invoker 调用、Temporal signal/query 调用
func (h *JavaHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey)
	if !ok {
		return
	}
	for _, c := range hc.calls {
		callerID := findEnclosingFunc(hc.funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if h.emitJavaTemporalInvoker(c, callerID, hc.tenv, hc.valueFields, em.FilePath, src, em.Result, em.Context) {
			continue
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.name, PkgName: "*", Language: basetypes.LanguageJava, IsResolved: false}
		toNode.Name = c.name
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		edge.Source = basetypes.SourceUnknown
		if c.isSelector {
			if recvType := h.resolveJavaCallReceiverType(c.receiver, hc.tenv, em.Result); recvType != "" {
				edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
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
			startEdge.Source = basetypes.SourceUnknown
			startEdge.Via = basetypes.ViaTemporalStart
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
			signalEdge.Source = basetypes.SourceUnknown
			signalEdge.Via = via
			signalEdge.Meta = map[string]any{basetypes.MetaTemporalKind: c.tempSignalKind, basetypes.MetaTemporalName: c.tempSignalName}
			langutils.StampReturnUsage(signalEdge, c.returnUsage)
			em.Result.AddEdge(em.PrepareEdge(signalEdge))
		}
	}
}
