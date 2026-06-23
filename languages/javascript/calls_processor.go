package javascript

import (
	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessCalls 发射调用边：成员调用、new 表达式、RN Native 调用、普通函数调用
func (h *JSHandler) ProcessCalls(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey)
	if !ok {
		return
	}
	funcRanges := langutils2.BuildFuncRanges(em.Result)

	for _, c := range hc.calls {
		callerID := langutils2.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if c.isMember {
			if module := langutils2.DetectRNNativeModule(c.receiver, hc.rnVars); module != "" {
				edge := basetypes.MakeEdge(basetypes.NodeString(callerID), basetypes.ToNode{Name: c.name, TypeName: module, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount, Meta: map[string]any{basetypes.MetaBridge: "rn"}}, basetypes.EdgeCalls, em.FilePath, c.line)
				edge.Meta = map[string]any{"via": langutils2.RNNativeVia, basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.name}
				em.Result.Edges = append(em.Result.Edges, edge)
				continue
			}
		}
		if c.isMember {
			toNode := langutils2.BuildMemberToNode("*", c.name, basetypes.LanguageJavaScript)
			toNode.ArgCount = c.argCount
			em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line))
			continue
		}
		if c.isNew {
			toNode := langutils2.BuildMemberToNode("*", c.name, basetypes.LanguageJavaScript)
			toNode.ArgCount = c.argCount
			toNode.NodeKind = basetypes.KindMethod
			edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			em.Result.Edges = append(em.Result.Edges, edge)
			continue
		}
		toNode := langutils2.BuildSymbolToNode(c.name, basetypes.LanguageJavaScript, basetypes.KindFunction)
		toNode.ArgCount = c.argCount
		em.Result.Edges = append(em.Result.Edges, basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, basetypes.EdgeCalls, em.FilePath, c.line))
	}
}
