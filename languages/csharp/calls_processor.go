package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射延迟采集的调用边
// 实现 CallProcessor 接口，从 ProcessDataflow 拆分而来
func (h *CSharpHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[csharpHandlerContext](ctx, csharpCtxKey)
	if !ok {
		return
	}

	funcRanges := buildFuncRanges(em.Result)
	for _, c := range hc.calls {
		callerID := findEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if c.isMember {
			var receiverNode *sitter.Node
			if c.node != nil {
				function := c.node.ChildByFieldName("function")
				if function != nil && function.Type() == "member_access_expression" {
					receiverNode = function.ChildByFieldName("expression")
				}
			}
			recvType := resolveCSharpReceiverTypeFromText(c.receiver, receiverNode, src, callerID, em.Result, hc.tenv, hc.aliases)
			if recvType != "" {
				methodID := findCSharpMethodNodeID(hc.methodIndex, recvType, c.name)
				if methodID != "" {
					toNode := basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: c.argCount}
					em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(
						basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line,
					))
					continue
				}
				toNode := langutils.BuildMemberToNode(recvType, c.name, basetypes.LanguageCSharp)
				toNode.ArgCount = c.argCount
				em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line))
				continue
			}
		}
		toNode := langutils.BuildMemberToNode("*", c.name, basetypes.LanguageCSharp)
		toNode.ArgCount = c.argCount
		em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line))
	}
}
