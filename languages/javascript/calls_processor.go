package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射调用边：成员调用、new 表达式、RN Native 调用、普通函数调用
func (h *JSHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey)
	if !ok {
		return
	}
	funcRanges := langutils.BuildFuncRanges(em.Result)

	for _, c := range hc.calls {
		callerID := langutils.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if c.isMember {
			if module := langutils.DetectRNNativeModule(c.receiver, hc.rnVars); module != "" {
				edge := basetypes.MakeEdge(callerID, fromUID, basetypes.ToNode{Name: c.name, TypeName: module, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount, Meta: map[string]any{basetypes.MetaBridge: "rn"}}, basetypes.EdgeCalls, em.FilePath, c.line)
				edge.Meta = map[string]any{"via": langutils.RNNativeVia, basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.name}
				em.Result.Edges = append(em.Result.Edges, edge)
				continue
			}
		}
		if c.isMember {
			toNode := langutils.BuildMemberToNode("*", c.name, basetypes.LanguageJavaScript)
			toNode.ArgCount = c.argCount
			em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(callerID, fromUID, toNode, basetypes.EdgeCalls, em.FilePath, c.line))
			continue
		}
		if c.isNew {
			toNode := langutils.BuildMemberToNode("*", c.name, basetypes.LanguageJavaScript)
			toNode.ArgCount = c.argCount
			toNode.NodeKind = basetypes.KindMethod
			edge := basetypes.MakeEdge(callerID, fromUID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			em.Result.Edges = append(em.Result.Edges, edge)
			continue
		}
		toNode := langutils.BuildSymbolToNode(c.name, basetypes.LanguageJavaScript, basetypes.KindFunction)
		toNode.ArgCount = c.argCount
		em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(callerID, fromUID, toNode, basetypes.EdgeCalls, em.FilePath, c.line))
	}
}
