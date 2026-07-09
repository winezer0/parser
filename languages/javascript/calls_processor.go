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
				toNode := basetypes.ToNode{Name: c.name, TypeName: module, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}
				edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
				edge.Meta = map[string]any{basetypes.MetaVia: langutils.RNNativeVia, basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.name, basetypes.MetaBridge: "rn"}
				em.Result.AddEdge(edge)
				continue
			}
		}

		if c.isMember {
			toNode := basetypes.MakeToNodeMember("*", c.name, basetypes.LanguageJavaScript)
			toNode.ArgCount = c.argCount
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			em.Result.AddEdge(edge)
			continue
		}

		if c.isNew {
			toNode := basetypes.MakeToNodeMember("*", c.name, basetypes.LanguageJavaScript)
			toNode.ArgCount = c.argCount
			toNode.NodeKind = basetypes.KindMethod
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			em.Result.AddEdge(edge)
			continue
		}

		toNode := basetypes.MakeToNodeSymbol(c.name, basetypes.LanguageJavaScript, basetypes.KindFunction)
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		em.Result.AddEdge(edge)
	}
}
