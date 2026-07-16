package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// ProcessCalls 发射延迟采集的调用边和顶层变量节点
// 实现 CallProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *TSHandler) ProcessCalls(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if !ok {
		return
	}

	rnVars := langutils.RNNativeModuleVars(src)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	for _, c := range hc.calls {
		callerID := langutils.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if c.isNew {
			toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false, ArgCount: c.argCount}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaIsConstructor: true}
			em.AddEdgeObj(edge)
			continue
		}
		if !c.isMember {
			toNode := basetypes.ToNode{Name: c.name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: c.argCount}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			em.AddEdgeObj(edge)
			continue
		}
		if module := langutils.DetectRNNativeModule(c.receiver, rnVars); module != "" {
			toNode := basetypes.ToNode{Name: c.method, TypeName: module, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false, ArgCount: c.argCount}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Meta = map[string]any{basetypes.MetaVia: langutils.RNNativeVia, basetypes.MetaRNModule: module, basetypes.MetaRNMethod: c.method, basetypes.MetaBridge: "rn"}
			em.AddEdgeObj(edge)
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
			em.AddEdgeObj(edge)
			continue
		}
		toNode := basetypes.ToNode{TypeName: "*", Method: c.method, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindMethod, IsResolved: false}
		toNode.ArgCount = c.argCount
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
		if recvType, ok := hc.tenv[c.receiver]; ok {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		}
		em.AddEdgeObj(edge)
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
		em.AddNodeAndDefines(basetypes.KindVariable, v.name, v.startLn+1, 0, v.endLn+1, 0, "", nil, nil)
	}
}
