package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessCalls emits deferred call edges and top-level variable nodes
// Implements the CallProcessor interface, dispatched by Pipeline after ExtractNodes completes
func (h *TSHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if !ok {
		return
	}

	rnVars := langutils.RNNativeModuleVars(src)
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)
	for _, c := range hc.calls {
		callerID := funcRangeIndex.FindEnclosingFunc(c.line)
		if callerID == "" {
			continue
		}
		if c.isNew {
			toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false, ArgCount: c.argCount}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			em.Result.AddEdge(em.PrepareEdge(edge))
			continue
		}
		if !c.isMember {
			toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: c.argCount}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			em.Result.AddEdge(em.PrepareEdge(edge))
			continue
		}
		if module := langutils.DetectRNNativeModule(c.receiver, rnVars); module != "" {
			toNode := basetypes.ToNode{Name: c.method, TypeName: module, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Vias = []string{basetypes.ViaRNNative}
			edge.Meta = map[string]any{basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.method, basetypes.MetaBridge: "rn"}
			em.Result.AddEdge(em.PrepareEdge(edge))
			continue
		}
		if importPath, ok := hc.imports[c.receiver]; ok {
			toNode := basetypes.ToNode{Name: c.method,
				PkgName:    importPath,
				ImportType: basetypes.ImportTypeModule,
				Language:   basetypes.LanguageTypeScript,
				NodeKind:   basetypes.KindMethod,
				IsResolved: false,
				ArgCount:   c.argCount,
			}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			em.Result.AddEdge(em.PrepareEdge(edge))
			continue
		}
		toNode := basetypes.ToNode{TypeName: "*", Method: c.method, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false}
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		edge.Meta = map[string]any{basetypes.MetaReceiver: c.receiver}
		if recvType, ok := hc.tenv[c.receiver]; ok {
			edge.Meta[basetypes.MetaReceiverType] = recvType
		}
		em.Result.AddEdge(em.PrepareEdge(edge))
	}

	for _, v := range hc.vars {
		if hc.arrowNames[v.name] || v.defNode == nil {
			continue
		}
		parent := v.defNode.Parent()
		if parent != nil && parent.Type() == "export_statement" {
			parent = parent.Parent()
		}
		if parent == nil || parent.Type() != "program" {
			continue
		}
		if !em.TryAdd(em.DupeKey(v.name)) {
			continue
		}
		nodeAuto80 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindVariable, Name: v.name, StartLine: v.startLn + 1, StartCol: 0, EndLine: v.endLn + 1, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
		em.Result.AddNode(nodeAuto80)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto80.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: v.startLn + 1}))
	}
}
