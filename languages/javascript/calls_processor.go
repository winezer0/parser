package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessCalls emits the calling edge: member call, new expression, RN Native call, ordinary function call
func (h *JSHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey)
	if !ok {
		return
	}
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)

	for _, c := range hc.calls {
		callerID := funcRangeIndex.FindEnclosingFunc(c.line)
		if callerID == "" {
			continue
		}
		if c.isMember {
			if module := langutils.DetectRNNativeModule(c.receiver, hc.rnVars); module != "" {
				toNode := basetypes.ToNode{Name: c.name, TypeName: module, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}
				edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
				edge.Vias = []string{basetypes.ViaRNNative}
				edge.Meta = map[string]any{basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.name, basetypes.MetaBridge: "rn"}
				em.Result.AddEdge(em.PrepareEdge(edge))
				continue
			}
		}

		if c.isMember {
			toNode := basetypes.ToNode{TypeName: "*", Method: c.name, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindMethod, IsResolved: false}
			toNode.ArgCount = c.argCount
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaReceiver: c.receiver}
			em.Result.AddEdge(em.PrepareEdge(edge))
			continue
		}

		if c.isNew {
			// A constructor expression is an instantiation fact, not a method
			// call. Keep the type unresolved here; the codeindex resolver owns
			// import and inheritance binding after all files are indexed.
			toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindType, IsResolved: false}
			toNode.ArgCount = c.argCount
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeInstantiates, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			em.Result.AddEdge(em.PrepareEdge(edge))
			continue
		}

		toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: c.argCount}
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}
