package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射延迟采集的调用边
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
// 处理：普通调用边、Temporal invoker 调用、Temporal signal/query 调用
func (h *JavaHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey)
	if !ok {
		return
	}
	for _, c := range hc.calls {
		callerID := findEnclosingFunc(hc.funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if h.emitJavaTemporalInvoker(c, callerID, hc.tenv, hc.valueFields, em.FilePath, src, em.Result) {
			continue
		}
		toNode := basetypes.MakeToNodeMETH("", "", c.name, "*")
		toNode.Name = c.name
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		if c.isSelector {
			if recvType, ok := hc.tenv[c.receiver]; ok {
				edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
			} else if strings.Contains(c.receiver, ".") || strings.Contains(c.receiver, "(") {
				if chainType := langutils2.ResolveChainType(c.receiver, hc.tenv, em.Result); chainType != "" {
					edge.Meta = map[string]any{basetypes.MetaReceiverType: chainType}
				}
			}
		}
		langutils2.StampReturnUsage(edge, c.returnUsage)
		em.Result.Edges = append(em.Result.Edges, edge)

		if c.tempStartWorkflow != "" {
			startToNode := basetypes.MakeToNodeTYPE("", c.tempStartWorkflow, "")
			startToNode.NodeKind = "workflow"
			startToNode.ArgCount = c.argCount
			startEdge := basetypes.MakeEdgeWithMeta(basetypes.NodeString(callerID), startToNode, basetypes.EdgeCalls, em.FilePath, c.line, map[string]any{
				"via":                      "temporal.start",
				basetypes.MetaTemporalKind: "workflow",
				basetypes.MetaTemporalName: c.tempStartWorkflow,
			})
			langutils2.StampReturnUsage(startEdge, c.returnUsage)
			em.Result.Edges = append(em.Result.Edges, startEdge)
		}
		if c.tempSignalKind != "" && hc.tenv[c.receiver] == "WorkflowStub" {
			via := "temporal.signal-send"
			if c.tempSignalKind == "query" {
				via = "temporal.query-call"
			}
			signalToNode := basetypes.MakeToNodeMETH("", "", c.name, "*")
			signalToNode.Name = c.name
			signalToNode.ArgCount = c.argCount
			signalEdge := basetypes.MakeEdgeWithMeta(basetypes.NodeString(callerID), signalToNode, basetypes.EdgeCalls, em.FilePath, c.line, map[string]any{
				"via":                      via,
				basetypes.MetaTemporalKind: c.tempSignalKind,
				basetypes.MetaTemporalName: c.tempSignalName,
			})
			langutils2.StampReturnUsage(signalEdge, c.returnUsage)
			em.Result.Edges = append(em.Result.Edges, signalEdge)
		}
	}
}
